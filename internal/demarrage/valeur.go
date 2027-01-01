package demarrage

// ArgumentVeille is the argument that starts the program in watch mode: no window, only the small watcher that
// opens the window when WoW starts (see internal/veille).
const ArgumentVeille = "--veille"

// ValeurRegistre is the text written in the Run key: the program's path in quotes, then the watch-mode argument.
// An older value without the argument still counts as "on": it is written again at the next start.
func ValeurRegistre(exe string) string {
	return `"` + exe + `" ` + ArgumentVeille
}
