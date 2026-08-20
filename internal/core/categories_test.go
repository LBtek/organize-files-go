package core

import "testing"

func TestFileExtension(t *testing.T) {
	cases := map[string]string{
		"foto.JPG":      "jpg",
		"Foto.PnG":      "png",
		"backup.tar.gz": "tar.gz",
		"backup.TAR.GZ": "tar.gz",
		"data.tar.xz":   "tar.xz",
		"Makefile":      "makefile",
		".bashrc":       "bashrc",
	}
	for name, want := range cases {
		if got := FileExtension(name); got != want {
			t.Errorf("FileExtension(%q) = %q; want %q", name, got, want)
		}
	}
}

func TestCategorize(t *testing.T) {
	cases := map[string]string{
		"a.jpg":    "imagens",
		"a.gif":    "gifs",
		"a.pdf":    "pdf",
		"a.go":     "código",
		"a.ttf":    "fontes",
		"a.tar.gz": "compactados",
		"a.mp3":    "audio",
		"a.mp4":    "vídeo",
	}
	for name, want := range cases {
		if got := Categorize(name); got != want {
			t.Errorf("Categorize(%q) = %q; want %q", name, got, want)
		}
	}
}

func TestCategorizeUnknown(t *testing.T) {
	for _, name := range []string{"a.xyzzy", "README"} {
		if got := Categorize(name); got != "" {
			t.Errorf("Categorize(%q) = %q; want \"\"", name, got)
		}
	}
}
