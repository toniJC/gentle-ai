package brand

import "testing"

// TestStartupPhrasesPoolNonEmpty verifies the startup-phrase pool (design v2
// §8 / spec R4) has at least the three phrases sourced from the BIP plan.
func TestStartupPhrasesPoolNonEmpty(t *testing.T) {
	if len(StartupPhrases) < 3 {
		t.Fatalf("StartupPhrases has %d entries, want >= 3", len(StartupPhrases))
	}
	want := []string{
		"Listo para trabajar. Si el código es un desastre, aviso: no hago milagros, hago SDD.",
		"Aquí Bipper. Arquitecto senior, ironía incluida, chapuzas no.",
		"Primero spec, luego código. Nunca al revés.",
	}
	for _, phrase := range want {
		found := false
		for _, p := range StartupPhrases {
			if p == phrase {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("StartupPhrases missing expected phrase %q", phrase)
		}
	}
}

// TestRandomStartupPhraseReturnsPoolMember verifies RandomStartupPhrase
// always returns a value drawn from the StartupPhrases pool.
func TestRandomStartupPhraseReturnsPoolMember(t *testing.T) {
	for i := 0; i < 20; i++ {
		got := RandomStartupPhrase()
		found := false
		for _, p := range StartupPhrases {
			if p == got {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("RandomStartupPhrase() = %q, not a member of StartupPhrases", got)
		}
	}
}

// TestRandomStartupPhraseUsesSeam verifies the injectable random seam
// selects the phrase at the returned index (deterministic override, so this
// test never depends on real randomness).
func TestRandomStartupPhraseUsesSeam(t *testing.T) {
	original := randIntn
	defer func() { randIntn = original }()

	randIntn = func(n int) int { return 1 }

	got := RandomStartupPhrase()
	want := StartupPhrases[1]
	if got != want {
		t.Errorf("RandomStartupPhrase() with randIntn forced to 1 = %q, want %q", got, want)
	}
}
