package main

import (
	"testing"
	"time"
)

// Une panique dans un goroutine isolé ne doit pas tuer le processus :
// safeGo la transforme en ligne de journal. Si le recover ne fonctionnait
// pas, ce test ferait mourir le binaire de test immédiatement.
func TestSafeGoRecoversPanics(t *testing.T) {
	done := make(chan struct{})
	safeGo("test", func() {
		defer close(done) // exécuté pendant le déballage de la panique, avant le recover
		panic("panique de test")
	})
	<-done
	time.Sleep(50 * time.Millisecond)
	// Arrivés ici : le processus a survécu à la panique.
}
