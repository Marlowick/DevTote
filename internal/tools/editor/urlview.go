package editor

// ToggleURL shows the URL panel beside the text, or hides it.
func (t *Tab) ToggleURL() { t.togglePanel(panelURL) }

// URLOpen reports whether the URL panel shows.
func (t *Tab) URLOpen() bool { return t.panel == panelURL }

// SetURLQueryValue sets the value of the query parameter at index i, for
// tests and for a command that edits one.
func (t *Tab) SetURLQueryValue(i int, value string) { t.url.SetQueryValue(i, value) }

// URLPreview returns the URL the panel's fields make, for tests.
func (t *Tab) URLPreview() string { return t.url.Preview() }

// URLParamCount returns how many parameters the panel holds, for tests.
func (t *Tab) URLParamCount() int { return t.url.ParamCount() }
