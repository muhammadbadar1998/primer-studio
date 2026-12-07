//go:build js && wasm

package storage

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"syscall/js"
	"time"
)

// WASMProvider stores configs in localStorage and exports via browser downloads.
type WASMProvider struct {
	prefix string
}

func NewWASMProvider() *WASMProvider {
	return &WASMProvider{prefix: "primer-studio:config:"}
}

func (p *WASMProvider) store() (js.Value, error) {
	ls := js.Global().Get("localStorage")
	if !ls.Truthy() {
		return js.Undefined(), errors.New("localStorage is unavailable")
	}
	return ls, nil
}

func (p *WASMProvider) ListConfigs() ([]Entry, error) {
	ls, err := p.store()
	if err != nil {
		return nil, err
	}
	n := ls.Get("length").Int()
	out := make([]Entry, 0, n)
	for i := 0; i < n; i++ {
		key := ls.Call("key", i)
		if !key.Truthy() {
			continue
		}
		k := key.String()
		if !strings.HasPrefix(k, p.prefix) {
			continue
		}
		value := ls.Call("getItem", k)
		size := int64(0)
		if value.Truthy() {
			size = int64(len(value.String()))
		}
		out = append(out, Entry{Name: strings.TrimPrefix(k, p.prefix), Modified: time.Time{}, Size: size})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (p *WASMProvider) SaveConfig(name string, data []byte) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("localStorage write failed: %v", r)
		}
	}()
	ls, err := p.store()
	if err != nil {
		return err
	}
	key := p.prefix + sanitize(name)
	ls.Call("setItem", key, string(data))
	return nil
}

func sanitize(name string) string {
	out := strings.TrimSpace(name)
	out = strings.ReplaceAll(out, "/", "_")
	out = strings.ReplaceAll(out, "\\", "_")
	if out == "" {
		out = "scenario"
	}
	if !strings.HasSuffix(strings.ToLower(out), ".json") {
		out += ".json"
	}
	return out
}

func (p *WASMProvider) LoadConfig(name string) ([]byte, error) {
	ls, err := p.store()
	if err != nil {
		return nil, err
	}
	value := ls.Call("getItem", p.prefix+sanitize(name))
	if !value.Truthy() {
		return nil, fmt.Errorf("config %q not found", name)
	}
	return []byte(value.String()), nil
}

func (p *WASMProvider) DeleteConfig(name string) error {
	ls, err := p.store()
	if err != nil {
		return err
	}
	ls.Call("removeItem", p.prefix+sanitize(name))
	return nil
}

func (p *WASMProvider) Export(name string, data []byte, mime string) (string, error) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return "", errors.New("document is unavailable")
	}
	u8 := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(u8, data)
	blob := js.Global().Get("Blob").New(
		js.Global().Get("Array").New(u8),
		map[string]any{"type": mime},
	)
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", name)
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	a.Call("remove")
	js.Global().Get("URL").Call("revokeObjectURL", url)
	return "browser download: " + name, nil
}

func (p *WASMProvider) ImportJSON() (string, []byte, error) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return "", nil, errors.New("document is unavailable")
	}
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", ".json,application/json")
	input.Get("style").Set("display", "none")
	doc.Get("body").Call("appendChild", input)

	type result struct {
		name string
		data []byte
		err  error
	}
	ch := make(chan result, 1)
	var onChange js.Func
	onChange = js.FuncOf(func(this js.Value, args []js.Value) any {
		files := input.Get("files")
		if files.Length() == 0 {
			return nil
		}
		file := files.Index(0)
		name := file.Get("name").String()
		reader := js.Global().Get("FileReader").New()
		var onLoad js.Func
		onLoad = js.FuncOf(func(this js.Value, args []js.Value) any {
			text := reader.Get("result").String()
			ch <- result{name: name, data: []byte(text)}
			input.Call("remove")
			onLoad.Release()
			onChange.Release()
			return nil
		})
		reader.Set("onload", onLoad)
		reader.Call("readAsText", file)
		return nil
	})
	input.Set("onchange", onChange)
	input.Call("click")

	select {
	case r := <-ch:
		return r.name, r.data, r.err
	case <-time.After(5 * time.Minute):
		onChange.Release()
		input.Call("remove")
		return "", nil, errors.New("import cancelled or timed out")
	}
}
