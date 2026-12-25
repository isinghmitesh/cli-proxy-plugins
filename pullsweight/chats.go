package main

// Since version 0.5.0 the table chat_hours says which chats were active in which
// hour, and what they called. For the time before it, the records have a chat's
// first and last request, and for each tool how often the chat called it and
// when it last did. That doesn't always say whether a chat that went on after a
// window was in it. So a count of chats can be a range. The calls of each hour
// are exact, and they narrow the range: somebody made every one of them.

// visit is a chat in a window, or one that may have been there.
type visit struct {
	*chat
	sure    bool   // it sent a request in the window
	set     string // the tool definitions its agent sent
	setSure bool   // that was its set at the end of the window, not one from later
	since   int64  // in a live window, when it starts
	// calls are the tools it called in a window in the past, by tool + "\x00" +
	// detail, and whether that is sure.
	calls map[string]bool
}

// each lists the tools the chat called in the window, and whether that is sure.
func (v *visit) each(yield func(key string, sure bool) bool) {
	if v.since != 0 {
		for k, u := range v.Used {
			if u[1] >= v.since && !yield(k, true) {
				return
			}
		}
		return
	}
	for k, sure := range v.calls {
		if !yield(k, sure) {
			return
		}
	}
}

// personTool is one person and a tool + "\x00" + detail.
type personTool struct{ person, key string }

// visits lists the chats of a window. spare is nil if all of it is sure.
// Otherwise it has the calls from before chat_hours that no sure chat accounts
// for, and every tool called then is in it, also with 0. The caller holds st if
// d is the plugin's own.
func (d *db) visits(w window) (chats []*visit, spare map[personTool]int64) {
	if w.live {
		since := w.firstSecond()
		for _, c := range d.chats {
			if c.Last >= since {
				chats = append(chats, &visit{chat: c, sure: true, set: c.Toolset, setSure: true, since: since})
			}
		}
		return chats, nil
	}

	open := d.openUntil(w)
	found := d.listed(w, open)
	if open > w.start*3600 {
		spare = d.guess(w.start*3600, open, found)
	}
	for _, v := range found {
		if !v.setSure {
			// The largest set of its life, which it had by its last request.
			v.set, v.setSure = v.Toolset, v.Last < w.end*3600
		}
		chats = append(chats, v)
	}
	return chats, spare
}

// openUntil is when chat_hours starts to have every chat of a window, and the
// window's end if that is later or never.
func (d *db) openUntil(w window) int64 {
	if d.chatHours == nil {
		return w.end * 3600
	}
	return min(max(d.exact, w.start*3600), w.end*3600)
}

// listed are the chats that chat_hours has in a window, by ID. A chat's tool set
// is the one of its last hour, if chat_hours has every chat by then.
func (d *db) listed(w window, open int64) map[string]*visit {
	found, setFrom := map[string]*visit{}, map[string]int64{}
	for k, set := range d.chatHours {
		c := d.chats[k.Chat]
		if c == nil || !w.has(k.Hour) || k.Detail == rtkRewrote && k.Tool == "" {
			continue
		}
		v := found[k.Chat]
		if v == nil {
			v = &visit{chat: c, sure: true, calls: map[string]bool{}}
			found[k.Chat] = v
		}
		if k.Tool != "" {
			v.calls[k.Tool+"\x00"+k.Detail] = true
		} else if k.Hour*3600 >= open && k.Hour >= setFrom[k.Chat] {
			v.set, v.setSure, setFrom[k.Chat] = set, true, k.Hour
		}
	}
	return found
}

// guess adds the chats that were or may have been there between from and open,
// the time chat_hours doesn't cover, and what they called then. It returns the
// spare calls of visits.
func (d *db) guess(from, open int64, found map[string]*visit) map[personTool]int64 {
	// Which chats can have made a person's calls to a tool, and which ones did.
	callers := map[personTool]map[*visit]bool{}
	call := func(v *visit, key string, sure bool) {
		q := personTool{v.Person, key}
		if callers[q] == nil {
			callers[q] = map[*visit]bool{}
		}
		callers[q][v] = callers[q][v] || sure
	}
	for k := range d.chatHours {
		if at := k.Hour * 3600; k.Tool != "" && at >= from && at < open && found[k.Chat] != nil {
			call(found[k.Chat], k.Tool+"\x00"+k.Detail, true)
		}
	}
	for id, c := range d.chats {
		if c.Last < from || c.First >= open {
			continue
		}
		v := found[id]
		if v == nil {
			v = &visit{chat: c, calls: map[string]bool{}}
			found[id] = v
		}
		v.sure = v.sure || c.First >= from || c.Last < open
		for k, u := range c.Used {
			if possible, sure := u.between(from, open); possible {
				call(v, k, sure)
			}
		}
	}

	spare := map[personTool]int64{}
	for k, a := range d.hours {
		if at := k.Hour * 3600; at >= from && at < open {
			spare[personTool{k.Person, k.Tool + "\x00" + k.Detail}] += a.Calls
		}
	}
	for q, vs := range callers {
		if spare[q] == 0 {
			continue // nobody called it
		}
		for v, sure := range vs {
			if sure || len(vs) == 1 { // or no other chat can have
				v.calls[q.key], v.sure = true, true
				spare[q]--
			} else {
				v.calls[q.key] = v.calls[q.key] // chat_hours can have it later in the window
			}
		}
	}
	return spare
}

// between says whether some use came between two moments. It is sure if the
// last one did. If the last one came later, an earlier one is possible, unless
// there was only one.
func (u use) between(from, to int64) (possible, sure bool) {
	if u[0] == 0 || u[1] < from || from >= to {
		return false, false
	}
	sure = u[1] < to
	return sure || u[0] > 1, sure
}

// chatCount is where a row keeps its number of chats: the least it can be, and
// the most if that is more.
type chatCount struct{ n, max *int64 }

// chatCounts adds up chats. rows is nil while every chat is sure. Otherwise it
// has the numbers behind each count by person.
type chatCounts struct{ rows map[chatCount]*rowChats }

type rowChats struct {
	capped bool // spare limits the unsure chats
	people map[string]*personChats
}

// personChats are one person's chats on one row.
type personChats struct {
	sure, unsure int64
	spare        int64 // calls that no sure chat accounts for
	called       bool  // there were calls, so there was a chat
}

func (c *chatCounts) of(row chatCount, person string) (*rowChats, *personChats) {
	r := c.rows[row]
	if r == nil {
		r = &rowChats{people: map[string]*personChats{}}
		c.rows[row] = r
	}
	p := r.people[person]
	if p == nil {
		p = &personChats{}
		r.people[person] = p
	}
	return r, p
}

// add counts one chat of a person.
func (c *chatCounts) add(row chatCount, person string, sure bool) {
	if c.rows == nil {
		*row.n++
		return
	}
	_, p := c.of(row, person)
	if sure {
		p.sure++
	} else {
		p.unsure++
	}
}

// limit says how many calls a person has that no sure chat accounts for. Each
// unsure chat needs one of them. Several limits add up.
func (c *chatCounts) limit(row chatCount, person string, spare int64) {
	r, p := c.of(row, person)
	r.capped = true
	p.spare += spare
}

// prove says that a person made calls, so at least one chat did.
func (c *chatCounts) prove(row chatCount, person string) {
	_, p := c.of(row, person)
	p.called = true
}

// settle writes the numbers into the rows. A row whose two ends are the same
// has no max.
func (c *chatCounts) settle() {
	for row, r := range c.rows {
		least, most := int64(0), int64(0)
		for _, p := range r.people {
			unsure := p.unsure
			if r.capped {
				unsure = max(0, min(unsure, p.spare))
			}
			most += p.sure + unsure
			least += p.sure
			if p.sure == 0 && unsure > 0 && p.called {
				least++
			}
		}
		*row.n = least
		if most > least {
			*row.max = most
		}
	}
}
