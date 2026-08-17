package fileguard
import ("os"; "sync")
type Guard struct { mu sync.Mutex; f *os.File }
func Open(f *os.File) *Guard { return &Guard{f: f} }
func (g *Guard) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.f == nil { return nil }
	if err := g.f.Sync(); err != nil { return err }
	return g.f.Close()
}
