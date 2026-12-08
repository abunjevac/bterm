package ui

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeCopyTerminal struct {
	selection bool
	kitty     bool
	copied    bool
	fed       []byte
}

func (f *fakeCopyTerminal) HasSelection() bool      { return f.selection }
func (f *fakeCopyTerminal) KittyDisambiguate() bool { return f.kitty }
func (f *fakeCopyTerminal) Copy()                   { f.copied = true }
func (f *fakeCopyTerminal) FeedChild(data []byte)   { f.fed = append(f.fed, data...) }

func TestCopyOrInterrupt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		term       *fakeCopyTerminal
		wantCopied bool
		wantFed    string
	}{
		{"selection copies, sends nothing", &fakeCopyTerminal{selection: true, kitty: true}, true, ""},
		{"selection without kitty copies", &fakeCopyTerminal{selection: true}, true, ""},
		{"no selection, kitty mode sends ctrl+c", &fakeCopyTerminal{kitty: true}, false, "\x1b[99;5u"},
		{"no selection, no kitty mode does nothing", &fakeCopyTerminal{}, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.wantCopied, copyOrInterrupt(tt.term))
			require.Equal(t, tt.wantCopied, tt.term.copied)
			require.Equal(t, tt.wantFed, string(tt.term.fed))
		})
	}
}

func TestCopyOrInterruptNilTerminal(t *testing.T) {
	t.Parallel()

	require.False(t, copyOrInterrupt(nil))
}

func TestForwardImagePaste(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		term    *fakeCopyTerminal
		wantFed string
	}{
		{"kitty mode sends kitty ctrl+v", &fakeCopyTerminal{kitty: true}, "\x1b[118;5u"},
		{"legacy mode sends control byte", &fakeCopyTerminal{}, "\x16"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			forwardImagePaste(tt.term)
			require.Equal(t, tt.wantFed, string(tt.term.fed))
		})
	}
}
