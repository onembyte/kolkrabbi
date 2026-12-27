package local

import "sync"

// showsAtOnce is how many models a server is asked about at the same time. For a cloud model Ollama
// asks ollama.com, so one after the other they take longer than anybody waits.
const showsAtOnce = 4

// sideBySide calls ask with every number below n, at most showsAtOnce of them at the same time, and
// returns when all are done.
func sideBySide(n int, ask func(int)) {
	places := make(chan struct{}, showsAtOnce)
	var asked sync.WaitGroup
	for i := range n {
		places <- struct{}{}
		asked.Go(func() {
			ask(i)
			<-places
		})
	}
	asked.Wait()
}
