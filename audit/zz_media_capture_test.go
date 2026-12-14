package app

// Scratch capture script (not part of the task): renders the bug at the
// base commit, in English, frame by frame through the app's own renderer.

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Ciao1019/ArcMD/internal/editor"
	"github.com/Ciao1019/ArcMD/internal/i18n"
	"github.com/Ciao1019/ArcMD/internal/vault"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// clipGIF draws a "screen recording": a dark panel with a ball bouncing
// across it and a progress bar, n frames of 50 ms.
func clipGIF(t *testing.T, w, h, n int) []byte {
	pal := color.Palette{
		color.RGBA{24, 28, 38, 255}, color.RGBA{250, 190, 40, 255},
		color.RGBA{90, 160, 250, 255}, color.RGBA{235, 235, 240, 255},
	}
	g := &gif.GIF{Config: image.Config{ColorModel: pal, Width: w, Height: h}}
	r := h / 6
	for i := range n {
		img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		// ball moves left to right and back
		ph := float64(i) / float64(n)
		x := int(float64(w-2*r) * (1 - absf(1-2*ph)))
		cx, cy := r+x, h/2
		for y := cy - r; y < cy+r; y++ {
			for xx := cx - r; xx < cx+r; xx++ {
				if (xx-cx)*(xx-cx)+(y-cy)*(y-cy) < r*r {
					img.SetColorIndex(xx, y, 1)
				}
			}
		}
		bar := image.Rect(0, h-h/20, w*(i+1)/n, h)
		draw.Draw(img, bar, &image.Uniform{pal[2]}, image.Point{}, draw.Src)
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 5)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func absf(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

type recorder struct {
	t   *testing.T
	dir string
	n   int
}

func (r *recorder) shoot(tt *ui.Tester, frames int, step time.Duration) {
	for range frames {
		tt.Advance(step)
		f, err := os.Create(filepath.Join(r.dir, fmt.Sprintf("f%05d.png", r.n)))
		if err != nil {
			r.t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
		r.n++
	}
}

func TestZZMediaCapture(t *testing.T) {
	out := os.Getenv("MEDIA_OUT")
	if out == "" {
		t.Skip("set MEDIA_OUT")
	}
	i18n.SetLanguage("en")
	defer i18n.SetLanguage("zh-Hans")
	a, tt := newTestApp(t)
	tt.SetLocale("en")
	i18n.SetLanguage("en")
	tt.SetLocale("en")
	rec := &recorder{t: t, dir: out}

	assets := filepath.Join(root(a), "assets")
	os.MkdirAll(assets, 0o755)
	small := clipGIF(t, 320, 180, 40)
	large := clipGIF(t, 960, 540, 60)
	os.WriteFile(filepath.Join(assets, "small-clip.gif"), small, 0o644)
	os.WriteFile(filepath.Join(assets, "screen-recording.gif"), large, 0o644)
	os.WriteFile(filepath.Join(assets, "cover-loop.gif"), clipGIF(t, 1200, 300, 40), 0o644)

	doc := editor.ImportMarkdown("# GIF test\n\nA small GIF (320x180):\n\n![small](assets/small-clip.gif)\n\nA screen recording GIF (960x540):\n\n![recording](assets/screen-recording.gif)\n\nEnd.")
	doc.Cover = "assets/cover-loop.gif"
	enc, _ := doc.Encode()
	vault.Write(root(a), "GIF test.arcmd", enc)
	a.refreshTree()
	a.open("GIF test.arcmd")
	tt.SetSize(1280, 1240)
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	// Scene 1: cover and large GIF frozen, small GIF playing.
	rec.shoot(tt, 60, 50*time.Millisecond)
	// Scene 2: open the screen recording in the lightbox: frozen.
	label := ""
	for _, s := range tt.Texts() {
		if strings.Contains(s, "screen-recording") || strings.Contains(s, "recording.gif") {
			t.Logf("text %q", s)
		}
		if strings.HasSuffix(s, "screen-recording.gif") && label == "" {
			label = s
		}
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	rec.shoot(tt, 40, 50*time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	// Scene 3: paste a GIF from the clipboard: it is saved as a .png.
	ed := a.doc.ed
	ed.SetSelection(ed.Len(), ed.Len())
	ed.RequestFocus = true
	tt.Frame()
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, clipGIF(t, 320, 180, 40)))))
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	tt.Scroll(640, 600, 0, 2000)
	tt.Advance(300 * time.Millisecond)
	rec.shoot(tt, 30, 50*time.Millisecond)
	pasted := ""
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "View image: Pasted") {
			pasted = s
		}
	}
	if err := tt.Click(pasted); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	rec.shoot(tt, 40, 50*time.Millisecond)
	t.Logf("blocks: %q", blockList(a))
}
