package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (m *windowManager) view() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
		if m.loadError != "" {
			ui.Text("Couldn’t load your windows").Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Text(m.loadError).Style(s.TextColor(s.Palette.Danger))
			return
		}
		hasSaveError := func() bool { return m.saveError.Get() != "" }
		ui.Show(hasSaveError, func() {
			ui.Text(m.saveError).Style(s.TextColor(s.Palette.Danger))
			ui.Button("Retry saving").OnClick(m.changed)
		})
		ui.DynamicOn(m.editID.Get, func(id string) {
			if id != "" {
				m.editor(true)
			} else {
				ui.Show(hasSaveError, func() { m.editor(false) })
			}
		})
	})
}

func (m *windowManager) editor(editing bool) {
	ui.Shortcut(0, ui.KeyEscape, m.cancelEdit)
	action := "Open"
	if editing {
		action = "Save changes"
		ui.Text("Edit window").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Field("URL", func() {
			ui.TextInput(m.url).OnSubmit(m.saveDraft).Ref(&m.urlInput).AutoFocus()
		}).Error(m.formError)
		ui.Field("Name", func() {
			ui.TextInput(m.name).OnSubmit(m.saveDraft)
		})
		ui.Checkbox(m.alwaysOnTop, "Always on top")
	} else {
		hasFormError := func() bool { return m.formError.Get() != "" }
		ui.TextInput(m.url).Placeholder("URL").OnSubmit(m.saveDraft).
			Ref(&m.urlInput).AutoFocus().Invalid(hasFormError).
			Style(s.Height(36), s.FontSize(14))
		ui.Show(hasFormError, func() {
			ui.Text(m.formError).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
	}
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		ui.Button("Cancel").Style(s.Height(28)).OnClick(m.cancelEdit)
		ui.PrimaryButton(action).Style(s.Height(28), s.MinWidth(72)).OnClick(m.saveDraft)
	})
}
