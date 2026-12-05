package win32

import "testing"

func TestParseHotkey(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantMod uint32
		wantKey uint32
		wantErr bool
	}{
		{
			name:    "default ctrl alt g",
			input:   "Ctrl+Alt+G",
			wantMod: ModControl | ModAlt,
			wantKey: uint32('G'),
		},
		{
			name:    "case insensitive with spaces and function key",
			input:   " control + shift + f9 ",
			wantMod: ModControl | ModShift,
			wantKey: 0x78,
		},
		{
			name:    "win modifier with digit",
			input:   "Win+Alt+5",
			wantMod: ModWin | ModAlt,
			wantKey: uint32('5'),
		},
		{
			name:    "missing modifier rejected",
			input:   "G",
			wantErr: true,
		},
		{
			name:    "missing key rejected",
			input:   "Ctrl+Alt",
			wantErr: true,
		},
		{
			name:    "unknown key rejected",
			input:   "Ctrl+Alt+Bogus",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseHotkey(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %+v", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got.Modifiers != tc.wantMod || got.Key != tc.wantKey {
				t.Fatalf("ParseHotkey(%q) = %+v, want mod=0x%x key=0x%x", tc.input, got, tc.wantMod, tc.wantKey)
			}
		})
	}
}
