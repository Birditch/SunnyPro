// Package luadec runs user-supplied Lua decryption scripts against captured
// bodies (HTTP/TCP/UDP/WS). Scripts live in <root>/scripts/lua and are
// re-read on every call (List/Decrypt) so edits take effect without restart.
// Invalid scripts are reported (OK=false + Err) so the UI can mark them red
// and non-selectable. See scripts/lua/README.md for the scripting contract.
package luadec

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

// Script is the metadata for one decryptor (for the UI selector).
type Script struct {
	Name string `json:"name"` // display name (file base if not set in script)
	File string `json:"file"` // file name, also the stable id
	Desc string `json:"desc"`
	OK   bool   `json:"ok"`  // false -> show red & disabled
	Err  string `json:"err"` // load/validate error (shown once)
}

// Context is passed to the Lua decrypt(ctx) function.
type Context struct {
	Protocol  string
	Direction string
	URL       string
	Host      string
	Data      []byte
}

// Engine resolves and runs scripts from a directory.
type Engine struct {
	mu  sync.Mutex
	dir string
}

func New(dir string) *Engine { return &Engine{dir: dir} }

// Dir returns the scripts directory.
func (e *Engine) Dir() string { return e.dir }

// List re-scans the directory and validates each .lua script.
func (e *Engine) List() []Script {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []Script{}
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		return out
	}
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".lua") {
			continue
		}
		out = append(out, validate(filepath.Join(e.dir, ent.Name()), ent.Name()))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// Decrypt loads the named script fresh and runs decrypt(ctx).
func (e *Engine) Decrypt(file string, ctx Context) ([]byte, error) {
	e.mu.Lock()
	path := filepath.Join(e.dir, filepath.Base(file))
	e.mu.Unlock()

	L := lua.NewState(lua.Options{SkipOpenLibs: false})
	defer L.Close()
	injectHelpers(L)
	if err := L.DoFile(path); err != nil {
		return nil, err
	}
	fn := L.GetGlobal("decrypt")
	if fn.Type() != lua.LTFunction {
		return nil, errors.New("脚本未定义 decrypt(ctx) 函数")
	}
	t := L.NewTable()
	L.SetField(t, "data", lua.LString(string(ctx.Data)))
	L.SetField(t, "protocol", lua.LString(ctx.Protocol))
	L.SetField(t, "direction", lua.LString(ctx.Direction))
	L.SetField(t, "url", lua.LString(ctx.URL))
	L.SetField(t, "host", lua.LString(ctx.Host))
	L.Push(fn)
	L.Push(t)
	if err := L.PCall(1, 1, nil); err != nil {
		return nil, err
	}
	ret := L.Get(-1)
	L.Pop(1)
	if ret.Type() != lua.LTString {
		return nil, errors.New("decrypt 必须返回字符串")
	}
	return []byte(lua.LVAsString(ret)), nil
}

// validate loads a script and checks it exposes decrypt(); reads name/desc.
func validate(path, file string) Script {
	s := Script{File: file, Name: strings.TrimSuffix(file, filepath.Ext(file))}
	L := lua.NewState(lua.Options{SkipOpenLibs: false})
	defer L.Close()
	injectHelpers(L)
	if err := L.DoFile(path); err != nil {
		s.Err = err.Error()
		return s
	}
	if L.GetGlobal("decrypt").Type() != lua.LTFunction {
		s.Err = "缺少 decrypt(ctx) 函数"
		return s
	}
	if v := L.GetGlobal("name"); v.Type() == lua.LTString {
		s.Name = v.String()
	}
	if v := L.GetGlobal("desc"); v.Type() == lua.LTString {
		s.Desc = v.String()
	}
	s.OK = true
	return s
}

// injectHelpers registers the sn.* helper table.
func injectHelpers(L *lua.LState) {
	mod := L.NewTable()
	reg := func(name string, fn lua.LGFunction) { L.SetField(mod, name, L.NewFunction(fn)) }

	reg("xor", func(L *lua.LState) int {
		data := []byte(L.CheckString(1))
		key := []byte(L.CheckString(2))
		if len(key) == 0 {
			L.Push(lua.LString(string(data)))
			return 1
		}
		out := make([]byte, len(data))
		for i := range data {
			out[i] = data[i] ^ key[i%len(key)]
		}
		L.Push(lua.LString(string(out)))
		return 1
	})
	reg("b64dec", func(L *lua.LState) int {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(L.CheckString(1)))
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(string(b)))
		return 1
	})
	reg("b64enc", func(L *lua.LState) int {
		L.Push(lua.LString(base64.StdEncoding.EncodeToString([]byte(L.CheckString(1)))))
		return 1
	})
	reg("hexdec", func(L *lua.LState) int {
		b, err := hex.DecodeString(strings.TrimSpace(L.CheckString(1)))
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(string(b)))
		return 1
	})
	reg("hexenc", func(L *lua.LState) int {
		L.Push(lua.LString(hex.EncodeToString([]byte(L.CheckString(1)))))
		return 1
	})
	reg("gunzip", func(L *lua.LState) int {
		r, err := gzip.NewReader(bytes.NewReader([]byte(L.CheckString(1))))
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		defer r.Close()
		b, err := io.ReadAll(r)
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(string(b)))
		return 1
	})
	reg("inflate", func(L *lua.LState) int {
		r, err := zlib.NewReader(bytes.NewReader([]byte(L.CheckString(1))))
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		defer r.Close()
		b, err := io.ReadAll(r)
		if err != nil {
			L.Push(lua.LNil)
			return 1
		}
		L.Push(lua.LString(string(b)))
		return 1
	})
	L.SetGlobal("sn", mod)
}
