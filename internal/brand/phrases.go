package brand

// StartupPhrase is the BIP Agent welcome-screen startup line (design v2 §8 /
// spec R4), sourced and adapted from bip-agent-plan-claude-code.md
// §"Personalidad de Bipper". It is a single fixed phrase rendered once on the
// welcome screen: keeping it constant makes internal/tui Model.View()
// deterministic in height (no per-frame flicker, since Bubbletea re-renders on
// every event) instead of selecting a random phrase on each render.
const StartupPhrase = "Aquí Bipper, tu arquitecto senior. Primero spec y orden, luego código, nunca al revés."
