package main

// Minimal SQLite access for the plugin's own database, the way Fair Share
// reads EasyCLIProxyAPI's price table. It loads the SQLite library that ships
// with the operating system when first needed, so the plugin links nothing
// new and still loads where SQLite is missing:
//   - macOS: /usr/lib/libsqlite3.dylib
//   - Linux: libsqlite3.so.0
//   - Windows 10 and later: winsqlite3.dll from System32

/*
#cgo linux LDFLAGS: -ldl
#include <stdint.h>
#include <stdlib.h>
#ifdef _WIN32
#include <windows.h>
#ifndef LOAD_LIBRARY_SEARCH_SYSTEM32
#define LOAD_LIBRARY_SEARCH_SYSTEM32 0x00000800
#endif
#else
#include <dlfcn.h>
#endif

typedef struct pw_db pw_db;
typedef struct pw_stmt pw_stmt;

typedef int (*pw_open_fn)(const char*, pw_db**, int, const char*);
typedef int (*pw_busy_fn)(pw_db*, int);
typedef int (*pw_prepare_fn)(pw_db*, const char*, int, pw_stmt**, const char**);
typedef int (*pw_stmt_fn)(pw_stmt*);
typedef const unsigned char* (*pw_text_fn)(pw_stmt*, int);
typedef int64_t (*pw_int_fn)(pw_stmt*, int);
typedef int (*pw_bind_int_fn)(pw_stmt*, int, int64_t);
typedef int (*pw_bind_text_fn)(pw_stmt*, int, const char*, int, void(*)(void*));
typedef int (*pw_close_fn)(pw_db*);
typedef const char* (*pw_errmsg_fn)(pw_db*);
typedef int (*pw_exec_fn)(pw_db*, const char*, void*, void*, char**);

static pw_open_fn p_open;
static pw_busy_fn p_busy;
static pw_prepare_fn p_prepare;
static pw_stmt_fn p_step, p_finalize, p_reset, p_clear;
static pw_text_fn p_text;
static pw_int_fn p_int;
static pw_bind_int_fn p_bind_int;
static pw_bind_text_fn p_bind_text;
static pw_close_fn p_close;
static pw_errmsg_fn p_errmsg;
static pw_exec_fn p_exec;

static void* pw_sym(void* lib, const char* name) {
#ifdef _WIN32
	return (void*)GetProcAddress((HMODULE)lib, name);
#else
	return dlsym(lib, name);
#endif
}

static int pw_load(void) {
	void* lib = NULL;
#ifdef _WIN32
	lib = (void*)LoadLibraryExA("winsqlite3.dll", NULL, LOAD_LIBRARY_SEARCH_SYSTEM32);
#elif defined(__APPLE__)
	lib = dlopen("/usr/lib/libsqlite3.dylib", RTLD_NOW | RTLD_LOCAL);
#else
	lib = dlopen("libsqlite3.so.0", RTLD_NOW | RTLD_LOCAL);
	if (!lib) lib = dlopen("libsqlite3.so", RTLD_NOW | RTLD_LOCAL);
#endif
	if (!lib) return 0;
	p_open = (pw_open_fn)pw_sym(lib, "sqlite3_open_v2");
	p_busy = (pw_busy_fn)pw_sym(lib, "sqlite3_busy_timeout");
	p_prepare = (pw_prepare_fn)pw_sym(lib, "sqlite3_prepare_v2");
	p_step = (pw_stmt_fn)pw_sym(lib, "sqlite3_step");
	p_finalize = (pw_stmt_fn)pw_sym(lib, "sqlite3_finalize");
	p_reset = (pw_stmt_fn)pw_sym(lib, "sqlite3_reset");
	p_clear = (pw_stmt_fn)pw_sym(lib, "sqlite3_clear_bindings");
	p_text = (pw_text_fn)pw_sym(lib, "sqlite3_column_text");
	p_int = (pw_int_fn)pw_sym(lib, "sqlite3_column_int64");
	p_bind_int = (pw_bind_int_fn)pw_sym(lib, "sqlite3_bind_int64");
	p_bind_text = (pw_bind_text_fn)pw_sym(lib, "sqlite3_bind_text");
	p_close = (pw_close_fn)pw_sym(lib, "sqlite3_close_v2");
	p_errmsg = (pw_errmsg_fn)pw_sym(lib, "sqlite3_errmsg");
	p_exec = (pw_exec_fn)pw_sym(lib, "sqlite3_exec");
	return p_open && p_busy && p_prepare && p_step && p_finalize && p_reset && p_clear && p_text &&
		p_int && p_bind_int && p_bind_text && p_close && p_errmsg && p_exec;
}

static int pw_open(const char* path, int flags, pw_db** db) { return p_open(path, db, flags, NULL); }
static int pw_busy(pw_db* db, int ms) { return p_busy(db, ms); }
static int pw_prepare(pw_db* db, const char* sql, pw_stmt** st) { return p_prepare(db, sql, -1, st, NULL); }
static int pw_step(pw_stmt* st) { return p_step(st); }
static int pw_finalize(pw_stmt* st) { return p_finalize(st); }
static int pw_reset(pw_stmt* st) { p_clear(st); return p_reset(st); }
static const char* pw_text(pw_stmt* st, int i) { return (const char*)p_text(st, i); }
static int64_t pw_int(pw_stmt* st, int i) { return p_int(st, i); }
static int pw_bind_int(pw_stmt* st, int i, int64_t v) { return p_bind_int(st, i, v); }
// SQLITE_TRANSIENT: SQLite copies the text, so Go can free it at once.
static int pw_bind_text(pw_stmt* st, int i, const char* v, int n) { return p_bind_text(st, i, v, n, (void(*)(void*))-1); }
static int pw_close(pw_db* db) { return p_close(db); }
static const char* pw_errmsg(pw_db* db) { return p_errmsg(db); }
static int pw_exec(pw_db* db, const char* sql) { return p_exec(db, sql, NULL, NULL, NULL); }
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

const (
	sqliteOK        = 0
	sqliteCorrupt   = 11
	sqliteNotADB    = 26
	sqliteHasRow    = 100
	sqliteDone      = 101
	sqliteReadOnly  = 0x1
	sqliteReadWrite = 0x2
	sqliteCreate    = 0x4
)

var (
	sqliteOnce      sync.Once
	sqliteAvailable bool
)

var errNoSQLite = errors.New("this system has no SQLite library, so counts are kept in memory only and start over when the core restarts")

type sqliteError struct {
	code int
	msg  string
}

func (e *sqliteError) Error() string { return e.msg }

// unreadable says whether SQLite can never read the file. Any other error, such
// as a lock or a full disk, can be gone the next time.
func unreadable(err error) bool {
	var e *sqliteError
	return errors.As(err, &e) && (e.code == sqliteCorrupt || e.code == sqliteNotADB)
}

type sqliteDB struct{ p *C.pw_db }

// sqliteOpen opens or creates the database at path.
func sqliteOpen(path string) (*sqliteDB, error) {
	return sqliteConnect(path, sqliteReadWrite|sqliteCreate)
}

// sqliteOpenReader opens the database at path for reading only.
func sqliteOpenReader(path string) (*sqliteDB, error) { return sqliteConnect(path, sqliteReadOnly) }

func sqliteConnect(path string, flags C.int) (*sqliteDB, error) {
	sqliteOnce.Do(func() { sqliteAvailable = C.pw_load() == 1 })
	if !sqliteAvailable {
		return nil, errNoSQLite
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var db *C.pw_db
	rc := C.pw_open(cpath, flags, &db)
	d := &sqliteDB{db}
	if rc != sqliteOK {
		err := d.err("open", rc)
		d.close()
		return nil, err
	}
	C.pw_busy(db, 5000)
	return d, nil
}

func (d *sqliteDB) err(what string, rc C.int) error {
	msg := fmt.Sprintf("code %d", int(rc))
	if d.p != nil {
		msg = C.GoString(C.pw_errmsg(d.p))
	}
	return &sqliteError{int(rc), "sqlite " + what + ": " + msg}
}

func (d *sqliteDB) close() {
	if d != nil && d.p != nil {
		C.pw_close(d.p)
		d.p = nil
	}
}

// exec runs statements that take no parameters and return no rows.
func (d *sqliteDB) exec(sql string) error {
	csql := C.CString(sql)
	defer C.free(unsafe.Pointer(csql))
	if rc := C.pw_exec(d.p, csql); rc != sqliteOK {
		return d.err("exec", rc)
	}
	return nil
}

type sqliteStmt struct {
	db *sqliteDB
	s  *C.pw_stmt
}

func (d *sqliteDB) prepare(sql string) (*sqliteStmt, error) {
	csql := C.CString(sql)
	defer C.free(unsafe.Pointer(csql))
	var s *C.pw_stmt
	if rc := C.pw_prepare(d.p, csql, &s); rc != sqliteOK {
		return nil, d.err("prepare", rc)
	}
	return &sqliteStmt{d, s}, nil
}

func (s *sqliteStmt) close() { C.pw_finalize(s.s) }

// bind sets the statement's parameters, which are int64, int or string.
func (s *sqliteStmt) bind(args []any) error {
	for i, a := range args {
		var rc C.int
		switch v := a.(type) {
		case int64:
			rc = C.pw_bind_int(s.s, C.int(i+1), C.int64_t(v))
		case int:
			rc = C.pw_bind_int(s.s, C.int(i+1), C.int64_t(v))
		case string:
			cv := C.CString(v)
			rc = C.pw_bind_text(s.s, C.int(i+1), cv, C.int(len(v)))
			C.free(unsafe.Pointer(cv))
		default:
			return fmt.Errorf("sqlite bind: unsupported %T", a)
		}
		if rc != sqliteOK {
			return s.db.err("bind", rc)
		}
	}
	return nil
}

// run executes the statement once with args, then resets it for the next run.
func (s *sqliteStmt) run(args ...any) error {
	defer C.pw_reset(s.s)
	if err := s.bind(args); err != nil {
		return err
	}
	for {
		switch rc := C.pw_step(s.s); rc {
		case sqliteHasRow:
		case sqliteDone:
			return nil
		default:
			return s.db.err("step", rc)
		}
	}
}

type sqliteRow struct{ s *C.pw_stmt }

func (r sqliteRow) text(i int) string { return C.GoString(C.pw_text(r.s, C.int(i))) }
func (r sqliteRow) int(i int) int64   { return int64(C.pw_int(r.s, C.int(i))) }

// query calls row once for each result row.
func (d *sqliteDB) query(sql string, row func(sqliteRow), args ...any) error {
	s, err := d.prepare(sql)
	if err != nil {
		return err
	}
	defer s.close()
	if err := s.bind(args); err != nil {
		return err
	}
	for {
		switch rc := C.pw_step(s.s); rc {
		case sqliteHasRow:
			row(sqliteRow{s.s})
		case sqliteDone:
			return nil
		default:
			return d.err("step", rc)
		}
	}
}
