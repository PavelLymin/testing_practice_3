package sqlite

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>

static int bind_text_transient(sqlite3_stmt *stmt, int index, const char *value, int length) {
    return sqlite3_bind_text(stmt, index, value, length, SQLITE_TRANSIENT);
}
static int bind_blob_transient(sqlite3_stmt *stmt, int index, const void *value, int length) {
    return sqlite3_bind_blob(stmt, index, value, length, SQLITE_TRANSIENT);
}
*/
import "C"

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unsafe"
)

func init() { sql.Register("sqlite3-local", &sqliteDriver{}) }

type sqliteDriver struct{}

type conn struct {
	db     *C.sqlite3
	mu     sync.Mutex
	closed bool
}

type stmt struct {
	conn   *conn
	stmt   *C.sqlite3_stmt
	closed bool
}

type rows struct {
	stmt            *stmt
	columns         []string
	finalizeOnClose bool
	closed          bool
}

type sqliteTx struct {
	conn *conn
	done bool
}

type sqliteError struct {
	Code    int
	Message string
}

func (e *sqliteError) Error() string { return e.Message }

func (d *sqliteDriver) Open(name string) (driver.Conn, error) {
	if strings.TrimSpace(name) == "" {
		name = "subscriptions.db"
	}
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	var handle *C.sqlite3
	flags := C.SQLITE_OPEN_READWRITE | C.SQLITE_OPEN_CREATE | C.SQLITE_OPEN_FULLMUTEX
	if rc := C.sqlite3_open_v2(cname, &handle, C.int(flags), nil); rc != C.SQLITE_OK {
		message := "unable to open SQLite database"
		if handle != nil {
			message = C.GoString(C.sqlite3_errmsg(handle))
			C.sqlite3_close_v2(handle)
		}
		return nil, &sqliteError{Code: int(rc), Message: message}
	}
	C.sqlite3_busy_timeout(handle, 5000)
	connection := &conn{db: handle}
	if _, err := connection.execDirect("PRAGMA foreign_keys = ON"); err != nil {
		C.sqlite3_close_v2(handle)
		return nil, err
	}
	return connection, nil
}

func (c *conn) Prepare(query string) (driver.Stmt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prepareLocked(query)
}

func (c *conn) prepareLocked(query string) (*stmt, error) {
	if c.closed {
		return nil, errors.New("SQLite connection is closed")
	}
	cquery := C.CString(query)
	defer C.free(unsafe.Pointer(cquery))
	var prepared *C.sqlite3_stmt
	if rc := C.sqlite3_prepare_v2(c.db, cquery, -1, &prepared, nil); rc != C.SQLITE_OK {
		return nil, c.lastError(rc)
	}
	return &stmt{conn: c, stmt: prepared}, nil
}

func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	if rc := C.sqlite3_close_v2(c.db); rc != C.SQLITE_OK {
		return c.lastError(rc)
	}
	return nil
}

func (c *conn) Begin() (driver.Tx, error) {
	if _, err := c.execDirect("BEGIN"); err != nil {
		return nil, err
	}
	return &sqliteTx{conn: c}, nil
}

func (c *conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.Begin()
}

func (c *conn) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("SQLite connection is closed")
	}
	return nil
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	prepared, err := c.prepareLocked(query)
	if err != nil {
		return nil, err
	}
	defer prepared.closeLocked()
	return prepared.execLocked(args)
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	prepared, err := c.prepareLocked(query)
	if err != nil {
		return nil, err
	}
	if err := prepared.bindLocked(args); err != nil {
		prepared.closeLocked()
		return nil, err
	}
	return newRows(prepared, true), nil
}

func (c *conn) execDirect(query string) (driver.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	prepared, err := c.prepareLocked(query)
	if err != nil {
		return nil, err
	}
	defer prepared.closeLocked()
	return prepared.execLocked(nil)
}

func (c *conn) lastError(code C.int) error {
	message := "SQLite error"
	if c.db != nil {
		message = C.GoString(C.sqlite3_errmsg(c.db))
	}
	return &sqliteError{Code: int(code), Message: message}
}

func (s *stmt) Close() error {
	s.conn.mu.Lock()
	defer s.conn.mu.Unlock()
	return s.closeLocked()
}

func (s *stmt) closeLocked() error {
	if s.closed {
		return nil
	}
	s.closed = true
	if rc := C.sqlite3_finalize(s.stmt); rc != C.SQLITE_OK {
		return s.conn.lastError(rc)
	}
	return nil
}

func (s *stmt) NumInput() int { return int(C.sqlite3_bind_parameter_count(s.stmt)) }

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	named := make([]driver.NamedValue, len(args))
	for i, value := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: value}
	}
	return s.ExecContext(context.Background(), named)
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	named := make([]driver.NamedValue, len(args))
	for i, value := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: value}
	}
	return s.QueryContext(context.Background(), named)
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.conn.mu.Lock()
	defer s.conn.mu.Unlock()
	if s.closed {
		return nil, errors.New("SQLite statement is closed")
	}
	return s.execLocked(args)
}

func (s *stmt) execLocked(args []driver.NamedValue) (driver.Result, error) {
	if err := s.bindLocked(args); err != nil {
		return nil, err
	}
	for {
		rc := C.sqlite3_step(s.stmt)
		if rc == C.SQLITE_DONE {
			break
		}
		if rc != C.SQLITE_ROW {
			s.resetLocked()
			return nil, s.conn.lastError(rc)
		}
	}
	result := driver.RowsAffected(C.sqlite3_changes(s.conn.db))
	lastID := int64(C.sqlite3_last_insert_rowid(s.conn.db))
	s.resetLocked()
	return resultWithID{affected: int64(result), lastInsertID: lastID}, nil
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.conn.mu.Lock()
	defer s.conn.mu.Unlock()
	if s.closed {
		return nil, errors.New("SQLite statement is closed")
	}
	if err := s.bindLocked(args); err != nil {
		return nil, err
	}
	return newRows(s, false), nil
}

func (s *stmt) bindLocked(args []driver.NamedValue) error {
	C.sqlite3_reset(s.stmt)
	C.sqlite3_clear_bindings(s.stmt)
	for i, arg := range args {
		index := C.int(i + 1)
		var rc C.int
		switch value := arg.Value.(type) {
		case nil:
			rc = C.sqlite3_bind_null(s.stmt, index)
		case int64:
			rc = C.sqlite3_bind_int64(s.stmt, index, C.sqlite3_int64(value))
		case int:
			rc = C.sqlite3_bind_int64(s.stmt, index, C.sqlite3_int64(value))
		case float64:
			rc = C.sqlite3_bind_double(s.stmt, index, C.double(value))
		case bool:
			iv := 0
			if value {
				iv = 1
			}
			rc = C.sqlite3_bind_int(s.stmt, index, C.int(iv))
		case string:
			cvalue := C.CString(value)
			rc = C.bind_text_transient(s.stmt, index, cvalue, C.int(len(value)))
			C.free(unsafe.Pointer(cvalue))
		case []byte:
			if value == nil {
				rc = C.sqlite3_bind_null(s.stmt, index)
			} else if len(value) == 0 {
				rc = C.bind_blob_transient(s.stmt, index, nil, 0)
			} else {
				rc = C.bind_blob_transient(s.stmt, index, unsafe.Pointer(&value[0]), C.int(len(value)))
			}
		case time.Time:
			text := value.UTC().Format("2006-01-02")
			cvalue := C.CString(text)
			rc = C.bind_text_transient(s.stmt, index, cvalue, C.int(len(text)))
			C.free(unsafe.Pointer(cvalue))
		default:
			return fmt.Errorf("unsupported SQLite parameter type %T", arg.Value)
		}
		if rc != C.SQLITE_OK {
			return s.conn.lastError(rc)
		}
	}
	return nil
}

func (s *stmt) resetLocked() { C.sqlite3_reset(s.stmt); C.sqlite3_clear_bindings(s.stmt) }

func newRows(s *stmt, finalize bool) *rows {
	count := int(C.sqlite3_column_count(s.stmt))
	columns := make([]string, count)
	for i := 0; i < count; i++ {
		columns[i] = C.GoString(C.sqlite3_column_name(s.stmt, C.int(i)))
	}
	return &rows{stmt: s, columns: columns, finalizeOnClose: finalize}
}

func (r *rows) Columns() []string { return r.columns }

func (r *rows) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	r.stmt.conn.mu.Lock()
	defer r.stmt.conn.mu.Unlock()
	if r.finalizeOnClose {
		return r.stmt.closeLocked()
	}
	r.stmt.resetLocked()
	return nil
}

func (r *rows) Next(destination []driver.Value) error {
	if r.closed {
		return io.EOF
	}
	r.stmt.conn.mu.Lock()
	defer r.stmt.conn.mu.Unlock()
	rc := C.sqlite3_step(r.stmt.stmt)
	if rc == C.SQLITE_DONE {
		r.stmt.resetLocked()
		return io.EOF
	}
	if rc != C.SQLITE_ROW {
		r.stmt.resetLocked()
		return r.stmt.conn.lastError(rc)
	}
	for i := range destination {
		column := C.int(i)
		switch C.sqlite3_column_type(r.stmt.stmt, column) {
		case C.SQLITE_INTEGER:
			destination[i] = int64(C.sqlite3_column_int64(r.stmt.stmt, column))
		case C.SQLITE_FLOAT:
			destination[i] = float64(C.sqlite3_column_double(r.stmt.stmt, column))
		case C.SQLITE_TEXT:
			text := C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_column_text(r.stmt.stmt, column))), C.sqlite3_column_bytes(r.stmt.stmt, column))
			declared := strings.ToUpper(strings.TrimSpace(C.GoString(C.sqlite3_column_decltype(r.stmt.stmt, column))))
			if declared == "DATE" || declared == "DATETIME" || declared == "TIMESTAMP" || declared == "TIMESTAMPTZ" {
				parsed, err := parseSQLiteTime(text, declared)
				if err != nil {
					return fmt.Errorf("parse SQLite %s value %q: %w", declared, text, err)
				}
				destination[i] = parsed
			} else {
				destination[i] = text
			}
		case C.SQLITE_BLOB:
			length := C.sqlite3_column_bytes(r.stmt.stmt, column)
			blob := C.sqlite3_column_blob(r.stmt.stmt, column)
			value := C.GoBytes(blob, length)
			destination[i] = value
		case C.SQLITE_NULL:
			destination[i] = nil
		default:
			destination[i] = nil
		}
	}
	return nil
}

func parseSQLiteTime(value, declared string) (time.Time, error) {
	formats := []string{"2006-01-02", "2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05", time.RFC3339Nano}
	for _, format := range formats {
		parsed, err := time.ParseInLocation(format, value, time.UTC)
		if err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported time representation for %s", declared)
}

type resultWithID struct {
	affected     int64
	lastInsertID int64
}

func (r resultWithID) LastInsertId() (int64, error) { return r.lastInsertID, nil }
func (r resultWithID) RowsAffected() (int64, error) { return r.affected, nil }

func (tx *sqliteTx) Commit() error {
	if tx.done {
		return errors.New("transaction already completed")
	}
	_, err := tx.conn.execDirect("COMMIT")
	tx.done = true
	return err
}
func (tx *sqliteTx) Rollback() error {
	if tx.done {
		return nil
	}
	_, err := tx.conn.execDirect("ROLLBACK")
	tx.done = true
	return err
}

var _ driver.Driver = (*sqliteDriver)(nil)
var _ driver.Conn = (*conn)(nil)
var _ driver.ConnBeginTx = (*conn)(nil)
var _ driver.ExecerContext = (*conn)(nil)
var _ driver.QueryerContext = (*conn)(nil)
var _ driver.Pinger = (*conn)(nil)
var _ driver.Stmt = (*stmt)(nil)
var _ driver.StmtExecContext = (*stmt)(nil)
var _ driver.StmtQueryContext = (*stmt)(nil)
var _ driver.Rows = (*rows)(nil)
var _ driver.Tx = (*sqliteTx)(nil)
