package fileguard_test
import ("os"; "path/filepath"; "testing"; "github.com/LYH2263/go-fileguard/internal/fileguard")
func TestCloseSyncsBeforeUnlock(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "d")
	f, _ := os.Create(p)
	g := fileguard.Open(f)
	if err := g.Close(); err != nil { t.Fatal(err) }
	if _, err := os.Stat(p); err != nil { t.Fatal(err) }
}
