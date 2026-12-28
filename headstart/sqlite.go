package main

// Minimal SQLite access. It loads the SQLite library that ships with the
// operating system when first needed, so the plugin links nothing new and
// still loads where SQLite is missing:
//   - macOS: /usr/lib/libsqlite3.dylib
//   - Linux: libsqlite3.so.0
//   - Windows 10 and later: winsqlite3.dll from System32
//
// Fair Share and Best Before each build from their own folder, so both have a
// copy of this file. Keep the copies the same.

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

typedef struct sq_db sq_db;
typedef struct sq_stmt sq_stmt;

typedef int (*sq_open_fn)(const char*, sq_db**, int, const char*);
typedef int (*sq_busy_fn)(sq_db*, int);
typedef int (*sq_prepare_fn)(sq_db*, const char*, int, sq_stmt**, const char**);
typedef int (*sq_stmt_fn)(sq_stmt*);
typedef const unsigned char* (*sq_text_fn)(sq_stmt*, int);
typedef int64_t (*sq_int_fn)(sq_stmt*, int);
typedef double (*sq_double_fn)(sq_stmt*, int);
typedef int (*sq_bind_int_fn)(sq_stmt*, int, int64_t);
typedef int (*sq_bind_double_fn)(sq_stmt*, int, double);
typedef int (*sq_bind_text_fn)(sq_stmt*, int, const char*, int, void(*)(void*));
typedef int (*sq_bind_null_fn)(sq_stmt*, int);
typedef int (*sq_close_fn)(sq_db*);
typedef const char* (*sq_errmsg_fn)(sq_db*);
typedef int (*sq_exec_fn)(sq_db*, const char*, void*, void*, char**);

static sq_open_fn p_open;
static sq_busy_fn p_busy;
static sq_prepare_fn p_prepare;
static sq_stmt_fn p_step, p_finalize, p_reset;
static sq_text_fn p_text;
static sq_int_fn p_int;
static sq_double_fn p_double;
static sq_bind_int_fn p_bind_int;
static sq_bind_double_fn p_bind_double;
static sq_bind_text_fn p_bind_text;
static sq_bind_null_fn p_bind_null;
static sq_close_fn p_close;
static sq_errmsg_fn p_errmsg;
static sq_exec_fn p_exec;

static void* sq_sym(void* lib, const char* name) {
#ifdef _WIN32
	return (void*)GetProcAddress((HMODULE)lib, name);
#else
	return dlsym(lib, name);
#endif
}

static int sq_load(void) {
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
	p_open = (sq_open_fn)sq_sym(lib, "sqlite3_open_v2");
	p_busy = (sq_busy_fn)sq_sym(lib, "sqlite3_busy_timeout");
	p_prepare = (sq_prepare_fn)sq_sym(lib, "sqlite3_prepare_v2");
	p_step = (sq_stmt_fn)sq_sym(lib, "sqlite3_step");
	p_finalize = (sq_stmt_fn)sq_sym(lib, "sqlite3_finalize");
	p_reset = (sq_stmt_fn)sq_sym(lib, "sqlite3_reset");
	p_text = (sq_text_fn)sq_sym(lib, "sqlite3_column_text");
	p_int = (sq_int_fn)sq_sym(lib, "sqlite3_column_int64");
	p_double = (sq_double_fn)sq_sym(lib, "sqlite3_column_double");
	p_bind_int = (sq_bind_int_fn)sq_sym(lib, "sqlite3_bind_int64");
	p_bind_double = (sq_bind_double_fn)sq_sym(lib, "sqlite3_bind_double");
	p_bind_text = (sq_bind_text_fn)sq_sym(lib, "sqlite3_bind_text");
	p_bind_null = (sq_bind_null_fn)sq_sym(lib, "sqlite3_bind_null");
	p_close = (sq_close_fn)sq_sym(lib, "sqlite3_close_v2");
	p_errmsg = (sq_errmsg_fn)sq_sym(lib, "sqlite3_errmsg");
	p_exec = (sq_exec_fn)sq_sym(lib, "sqlite3_exec");
	return p_open && p_busy && p_prepare && p_step && p_finalize && p_reset && p_text && p_int && p_double &&
		p_bind_int && p_bind_double && p_bind_text && p_bind_null && p_close && p_errmsg && p_exec;
}

static int sq_open(const char* path, int flags, sq_db** db) { return p_open(path, db, flags, NULL); }
static int sq_busy(sq_db* db, int ms) { return p_busy(db, ms); }
static int sq_prepare(sq_db* db, const char* sql, sq_stmt** st) { return p_prepare(db, sql, -1, st, NULL); }
static int sq_step(sq_stmt* st) { return p_step(st); }
static int sq_finalize(sq_stmt* st) { return p_finalize(st); }
static int sq_reset(sq_stmt* st) { return p_reset(st); }
static const char* sq_text(sq_stmt* st, int i) { return (const char*)p_text(st, i); }
static int64_t sq_int(sq_stmt* st, int i) { return p_int(st, i); }
static double sq_double(sq_stmt* st, int i) { return p_double(st, i); }
static int sq_bind_int(sq_stmt* st, int i, int64_t v) { return p_bind_int(st, i, v); }
static int sq_bind_double(sq_stmt* st, int i, double v) { return p_bind_double(st, i, v); }
// SQLITE_TRANSIENT: SQLite copies the text, so Go can free it at once.
static int sq_bind_text(sq_stmt* st, int i, const char* v, int n) { return p_bind_text(st, i, v, n, (void(*)(void*))-1); }
static int sq_bind_null(sq_stmt* st, int i) { return p_bind_null(st, i); }
static int sq_close(sq_db* db) { return p_close(db); }
static const char* sq_errmsg(sq_db* db) { return p_errmsg(db); }
static int sq_exec(sq_db* db, const char* sql) { return p_exec(db, sql, NULL, NULL, NULL); }
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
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

var errNoSQLite = errors.New("this system has no SQLite library")

type sqliteError struct {
	code int
	msg  string
}

func (e *sqliteError) Error() string { return e.msg }

type sqliteDB struct{ p *C.sq_db }

// hasSQLite loads the system's SQLite library on first use.
func hasSQLite() bool {
	sqliteOnce.Do(func() { sqliteAvailable = C.sq_load() == 1 })
	return sqliteAvailable
}

// sqliteOpen opens path. Read-only connections never change the file.
func sqliteOpen(path string, write bool) (*sqliteDB, error) {
	if !hasSQLite() {
		return nil, errNoSQLite
	}
	flags := C.int(sqliteReadOnly)
	if write {
		flags = sqliteReadWrite | sqliteCreate
	}
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var db *C.sq_db
	rc := C.sq_open(cpath, flags, &db)
	d := &sqliteDB{db}
	if rc != sqliteOK {
		err := d.err("open", rc)
		d.close()
		return nil, err
	}
	C.sq_busy(db, 2000)
	return d, nil
}

// sqliteStore opens the plugin's own database at path, readable by this user
// only, creates its tables and calls load. A damaged file, or one that isn't
// a database, is renamed and kept, and a new database takes its place.
func sqliteStore(path, schema string, load func(*sqliteDB) error) (*sqliteDB, error) {
	d, err := sqliteOpenStore(path, schema, load)
	var se *sqliteError
	if !errors.As(err, &se) || se.code != sqliteCorrupt && se.code != sqliteNotADB {
		return d, err
	}
	aside := fmt.Sprintf("%s.unreadable-%d", path, time.Now().UnixNano())
	fmt.Fprintf(os.Stderr, "%s can't be read (%v). Renaming it to %s and starting a new database\n", path, err, aside)
	for _, ext := range []string{"", "-wal", "-shm"} {
		if rerr := os.Rename(path+ext, aside+ext); rerr != nil && !os.IsNotExist(rerr) {
			return nil, fmt.Errorf("%w, and renaming it failed: %v", err, rerr)
		}
	}
	return sqliteOpenStore(path, schema, load)
}

func sqliteOpenStore(path, schema string, load func(*sqliteDB) error) (*sqliteDB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	d, err := sqliteOpen(path, true)
	if err != nil {
		return nil, err
	}
	// SQLite gives its -wal and -shm files the database's mode.
	err = os.Chmod(path, 0o600)
	if err == nil {
		err = d.exec("PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL;" + schema)
	}
	if err == nil {
		err = load(d)
	}
	if err != nil {
		d.close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

func (d *sqliteDB) err(what string, rc C.int) error {
	msg := fmt.Sprintf("code %d", int(rc))
	if d.p != nil {
		msg = C.GoString(C.sq_errmsg(d.p))
	}
	return &sqliteError{int(rc), "sqlite " + what + ": " + msg}
}

func (d *sqliteDB) close() {
	if d != nil && d.p != nil {
		C.sq_close(d.p)
		d.p = nil
	}
}

// exec runs statements that take no parameters and return no rows.
func (d *sqliteDB) exec(sql string) error {
	csql := C.CString(sql)
	defer C.free(unsafe.Pointer(csql))
	if rc := C.sq_exec(d.p, csql); rc != sqliteOK {
		return d.err("exec", rc)
	}
	return nil
}

// transaction runs f with the database locked for writing, and undoes its
// writes if it fails.
func (d *sqliteDB) transaction(f func() error) error {
	if err := d.exec("BEGIN IMMEDIATE"); err != nil {
		return err
	}
	err := f()
	if err == nil {
		err = d.exec("COMMIT")
	}
	if err != nil {
		_ = d.exec("ROLLBACK")
	}
	return err
}

type sqliteStmt struct {
	db *sqliteDB
	s  *C.sq_stmt
}

func (d *sqliteDB) prepare(sql string) (*sqliteStmt, error) {
	csql := C.CString(sql)
	defer C.free(unsafe.Pointer(csql))
	var s *C.sq_stmt
	if rc := C.sq_prepare(d.p, csql, &s); rc != sqliteOK {
		return nil, d.err("prepare", rc)
	}
	return &sqliteStmt{d, s}, nil
}

func (s *sqliteStmt) close() { C.sq_finalize(s.s) }

// bind sets the statement's parameters: int64, float64, string or nil.
func (s *sqliteStmt) bind(args []any) error {
	for i, a := range args {
		n := C.int(i + 1)
		var rc C.int
		switch v := a.(type) {
		case nil:
			rc = C.sq_bind_null(s.s, n)
		case int64:
			rc = C.sq_bind_int(s.s, n, C.int64_t(v))
		case float64:
			rc = C.sq_bind_double(s.s, n, C.double(v))
		case string:
			cv := C.CString(v)
			rc = C.sq_bind_text(s.s, n, cv, C.int(len(v)))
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

func (s *sqliteStmt) each(row func(sqliteRow), args []any) error {
	defer C.sq_reset(s.s)
	if err := s.bind(args); err != nil {
		return err
	}
	for {
		switch rc := C.sq_step(s.s); rc {
		case sqliteHasRow:
			row(sqliteRow{s.s})
		case sqliteDone:
			return nil
		default:
			return s.db.err("step", rc)
		}
	}
}

// run executes a statement that returns no rows. It can run again after.
func (s *sqliteStmt) run(args ...any) error { return s.each(func(sqliteRow) {}, args) }

type sqliteRow struct{ s *C.sq_stmt }

func (r sqliteRow) text(i int) string   { return C.GoString(C.sq_text(r.s, C.int(i))) }
func (r sqliteRow) int(i int) int64     { return int64(C.sq_int(r.s, C.int(i))) }
func (r sqliteRow) float(i int) float64 { return float64(C.sq_double(r.s, C.int(i))) }

// query calls row once for each result row.
func (d *sqliteDB) query(sql string, row func(sqliteRow), args ...any) error {
	s, err := d.prepare(sql)
	if err != nil {
		return err
	}
	defer s.close()
	return s.each(row, args)
}
