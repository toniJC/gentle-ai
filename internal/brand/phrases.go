package brand

import "math/rand"

// StartupPhrases is the pool of BIP Agent welcome-screen startup phrases
// (design v2 §8 / spec R4), sourced and adapted from
// bip-agent-plan-claude-code.md §"Personalidad de Bipper". One phrase is
// selected at random on each welcome-screen render (see
// internal/tui/screens/welcome.go).
var StartupPhrases = []string{
	"Listo para trabajar. Si el código es un desastre, aviso: no hago milagros, hago SDD.",
	"Aquí Bipper. Arquitecto senior, ironía incluida, chapuzas no.",
	"Primero spec, luego código. Nunca al revés.",
}

// randIntn is an injectable seam over math/rand.Intn so tests can force a
// deterministic phrase selection (mirrors the osReadFile seam pattern used
// in internal/components/theme/inject.go).
var randIntn = rand.Intn

// RandomStartupPhrase returns a randomly-selected phrase from
// StartupPhrases.
func RandomStartupPhrase() string {
	return StartupPhrases[randIntn(len(StartupPhrases))]
}
