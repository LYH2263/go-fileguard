package fileguard
import ("os"; "sync")
type Guard struct { mu sync.Mutex; f *os.File }
func Open(f *os.File) *Guard { return &Guard{f: f} }
func (g *Guard) Close() error {
	g.mu.Lock()
	err := g.f.Close()
	g.mu.Unlock()
	return g.f.Sync()
}
