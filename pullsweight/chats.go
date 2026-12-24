package main

// Which chats were in a window that ended in the past isn't always known. The
// records have a chat's first and last request, and for each tool how often the
// chat called it and when it last did. A chat that went on after the window may
// have been silent in it. So a count of chats can be a range. The calls of each
// hour are exact, and they narrow the range: somebody made every one of them.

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

// visits lists the chats of a window. For one in the past it also returns the
// calls that no sure chat accounts for. Every tool called in the window is
// there, also with 0. The caller holds st if d is the plugin's own.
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

	from, to := w.start*3600, w.end*3600
	callers := map[personTool][]*visit{}
	for _, c := range d.chats {
		if c.Last < from || c.First >= to {
			continue
		}
		v := &visit{chat: c, sure: c.First >= from || c.Last < to, set: c.Toolset, setSure: c.Last < to, calls: map[string]bool{}}
		for k, u := range c.Used {
			if possible, sure := u.between(from, to); possible {
				v.calls[k] = sure
				q := personTool{c.Person, k}
				callers[q] = append(callers[q], v)
			}
		}
		chats = append(chats, v)
	}

	spare = map[personTool]int64{}
	for k, a := range d.hours {
		if w.has(k.Hour) {
			spare[personTool{k.Person, k.Tool + "\x00" + k.Detail}] += a.Calls
		}
	}
	for q, vs := range callers {
		// Nobody called it, or only this chat can have.
		called, only := spare[q] > 0, len(vs) == 1
		for _, v := range vs {
			switch {
			case !called:
				delete(v.calls, q.key)
			case v.calls[q.key] || only:
				v.calls[q.key], v.sure = true, true
				spare[q]--
			}
		}
	}
	return chats, spare
}

// between says whether some use came between two moments. It is sure if the
// last one did. If the last one came later, an earlier one is possible, unless
// there was only one.
func (u use) between(from, to int64) (possible, sure bool) {
	if u[0] == 0 || u[1] < from {
		return false, false
	}
	sure = u[1] < to
	return sure || u[0] > 1, sure
}

// chatCount is where a row keeps its number of chats: the least it can be, and the
// most if that is more.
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
				unsure = min(unsure, p.spare)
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
