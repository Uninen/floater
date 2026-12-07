package main

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

type savedWindow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	AlwaysOnTop bool   `json:"alwaysOnTop"`
	Open        bool   `json:"open"`
}

type managedWindow interface {
	Show()
	Restore()
	Focus()
	Close()
	SetTitle(string)
	SetAlwaysOnTop(bool)
	Navigate(string)
	URL() string
	OnDidFinishLoad(func()) func()
	ReloadIgnoringCache()
}

type windowManager struct {
	windows     []savedWindow
	open        map[string]managedWindow
	create      func(savedWindow, func()) managedWindow
	changed     func()
	viewChanged func()
	dismiss     func()
	quitting    bool
	loadError   string
	saveError   *ui.Signal[string]
	editID      *ui.Signal[string]
	name        *ui.Signal[string]
	url         *ui.Signal[string]
	alwaysOnTop *ui.Signal[bool]
	formError   *ui.Signal[string]
	urlInput    ui.Element
}

func newWindowManager(windows []savedWindow, create func(savedWindow, func()) managedWindow) *windowManager {
	return &windowManager{
		windows:     windows,
		open:        make(map[string]managedWindow),
		create:      create,
		viewChanged: func() {},
		saveError:   ui.NewSignal(""),
		editID:      ui.NewSignal(""),
		name:        ui.NewSignal(""),
		url:         ui.NewSignal(""),
		alwaysOnTop: ui.NewSignal(false),
		formError:   ui.NewSignal(""),
	}
}

func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("Enter a website URL.")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || strings.ContainsAny(u.Host, " \t\r\n") {
		return "", fmt.Errorf("Enter a valid http:// or https:// website URL.")
	}
	return u.String(), nil
}

func (m *windowManager) index(id string) int {
	return slices.IndexFunc(m.windows, func(w savedWindow) bool { return w.ID == id })
}

func (m *windowManager) beginNew() {
	m.name.Set("")
	m.url.Set("")
	m.alwaysOnTop.Set(false)
	m.formError.Set("")
	m.editID.Set("")
}

func (m *windowManager) beginEdit(id string) {
	if i := m.index(id); i >= 0 {
		w := m.windows[i]
		m.name.Set(w.Name)
		m.url.Set(w.URL)
		m.alwaysOnTop.Set(w.AlwaysOnTop)
		m.formError.Set("")
		m.editID.Set(id)
	}
}

func (m *windowManager) cancelEdit() {
	m.formError.Set("")
	m.viewChanged()
	m.dismiss()
}

func (m *windowManager) viewSize() (int, int) {
	if m.loadError != "" || m.saveError.Peek() != "" {
		return 580, 480
	}
	if m.editID.Peek() == "" {
		return 440, urlFormHeight
	}
	height := 264
	if m.formError.Peek() != "" {
		height += 28
	}
	return 440, height
}

func (m *windowManager) saveDraft() {
	if m.loadError != "" {
		return
	}
	rawURL, err := normalizeURL(m.url.Peek())
	if err != nil {
		m.formError.Set(err.Error())
		m.urlInput.Focus()
		m.viewChanged()
		return
	}
	name := strings.TrimSpace(m.name.Peek())
	if name == "" {
		u, _ := url.Parse(rawURL)
		name = u.Hostname()
	}
	id := m.editID.Peek()
	alwaysOnTop := m.alwaysOnTop.Peek()
	if id == "" {
		w := savedWindow{ID: rand.Text(), Name: name, URL: rawURL, AlwaysOnTop: alwaysOnTop, Open: true}
		m.windows = append(m.windows, w)
		m.show(w.ID)
	} else if i := m.index(id); i >= 0 {
		previous := m.windows[i]
		w := &m.windows[i]
		w.Name, w.URL, w.AlwaysOnTop = name, rawURL, alwaysOnTop
		if native := m.open[w.ID]; native != nil {
			native.SetTitle(w.Name)
			native.SetAlwaysOnTop(w.AlwaysOnTop)
			if previous.URL != w.URL {
				native.Navigate(w.URL)
			}
		}
	}
	m.formError.Set("")
	m.changed()
	m.viewChanged()
	m.dismiss()
}

func (m *windowManager) show(id string) {
	i := m.index(id)
	if i < 0 {
		return
	}
	w := m.open[id]
	if w == nil {
		w = m.create(m.windows[i], func() { m.closed(id) })
		m.open[id] = w
	}
	w.Restore()
	w.Show()
	w.Focus()
	if !m.windows[i].Open {
		m.windows[i].Open = true
		m.changed()
	}
}

func (m *windowManager) restore() {
	for _, w := range m.windows {
		if w.Open {
			m.show(w.ID)
			win := m.open[w.ID]
			// Wait for the site so the refresh does not target an empty page.
			var off func()
			off = win.OnDidFinishLoad(func() {
				off()
				win.ReloadIgnoringCache()
			})
		}
	}
}

func (m *windowManager) quit() {
	m.quitting = true
	changed := false
	for i, w := range m.windows {
		if native := m.open[w.ID]; native != nil {
			url, err := normalizeURL(native.URL())
			if err == nil && url != w.URL {
				m.windows[i].URL = url
				changed = true
			}
		}
	}
	if changed {
		m.changed()
	}
}

func (m *windowManager) close(id string) {
	if w := m.open[id]; w != nil {
		w.Close()
	}
}

func (m *windowManager) closed(id string) {
	delete(m.open, id)
	// Quitting preserves the workspace; a deliberate close only shelves this window.
	if !m.quitting {
		if i := m.index(id); i >= 0 {
			m.windows[i].Open = false
			m.changed()
		}
	}
}

func (m *windowManager) setFloating(id string, floating bool) {
	if i := m.index(id); i >= 0 {
		m.windows[i].AlwaysOnTop = floating
		if w := m.open[id]; w != nil {
			w.SetAlwaysOnTop(floating)
		}
		m.changed()
	}
}

func (m *windowManager) remove(id string) {
	if i := m.index(id); i >= 0 {
		m.windows = slices.Delete(m.windows, i, i+1)
		m.close(id)
		m.changed()
	}
}
