package processing

import "testing"

func TestMagicBytes(t *testing.T) {
	cases := []struct {
		name  string
		data  []byte
		valid bool
	}{{"pdf", []byte("%PDF-1.7\nexample"), true}, {"png", []byte{137, 80, 78, 71, 13, 10, 26, 10}, true}, {"jpeg", []byte{255, 216, 255, 224}, true}, {"renamed html", []byte("<html>malicious</html>"), false}, {"empty", nil, false}, {"executable", []byte("MZ executable renamed.pdf"), false}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, valid := Detect(c.data)
			if valid != c.valid {
				t.Fatalf("valid=%v", valid)
			}
		})
	}
}
