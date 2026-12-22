package audio

import "sync"

// RenderFunc pulls interleaved float32 PCM samples into out.
// Called on the audio output thread; must not allocate or block.
type RenderFunc func(out []float32) int

// OutputDevice abstracts native audio hardware output (e.g. macOS Core Audio)
// from headless/test outputs.
type OutputDevice interface {
	Start(render RenderFunc) error
	Pause() error
	Resume() error
	Stop() error
	Close() error
}

// NullOutput is a deterministic, hardware-free OutputDevice for tests.
type NullOutput struct {
	mu      sync.Mutex
	running bool
	paused  bool
	render  RenderFunc
}

func NewNullOutput() *NullOutput {
	return &NullOutput{}
}

func (n *NullOutput) Start(render RenderFunc) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.render = render
	n.running = true
	n.paused = false
	return nil
}

func (n *NullOutput) Pause() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.paused = true
	return nil
}

func (n *NullOutput) Resume() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.paused = false
	return nil
}

func (n *NullOutput) Stop() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.running = false
	n.paused = false
	return nil
}

func (n *NullOutput) Close() error {
	return n.Stop()
}

// Pump pulls frames through the registered RenderFunc for testing.
func (n *NullOutput) Pump(samples int) []float32 {
	n.mu.Lock()
	render := n.render
	active := n.running && !n.paused
	n.mu.Unlock()

	out := make([]float32, samples)
	if active && render != nil {
		render(out)
	}
	return out
}
