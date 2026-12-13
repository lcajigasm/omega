// Package teach explains, for one catalogue step, what topgrade would do,
// what Mole would do, and why omega's step is different. The notes are
// static: nothing is fetched and nothing is run.
package teach

import (
	"fmt"
	"io"
)

// Lesson is the comparison for one step id.
type Lesson struct {
	ID       string `json:"id"`
	Topgrade string `json:"topgrade"`
	Mole     string `json:"mole"`
	Omega    string `json:"omega"`
	Why      string `json:"why"`
}

// ids are the steps the table covers, in the order help lists them.
var ids = []string{"brew", "apt", "trash", "clean", "docker"}

// IDs returns the step ids teaching knows.
func IDs() []string { return append([]string(nil), ids...) }

// Write prints the plain-text comparison. The labels are stable.
func Write(w io.Writer, lesson Lesson) {
	fmt.Fprintf(w, "step: %s\ntopgrade: %s\nmole: %s\nomega: %s\nwhy: %s\n",
		lesson.ID, lesson.Topgrade, lesson.Mole, lesson.Omega, lesson.Why)
}

// Lookup returns the note for id. clean and trash share one explanation:
// clean is omega's clean task, trash is the catalogue step that empties it.
func Lookup(id string) (Lesson, error) {
	lesson, ok := lessons[id]
	if !ok {
		return Lesson{}, fmt.Errorf("unknown step %q", id)
	}
	lesson.ID = id
	return lesson, nil
}

// lessons is a fixed comparison. The wording matches the catalogue:
// brew is one upgrade step with a free-space guard, apt does not
// autoremove, trash only empties the Trash, and docker prune does not
// delete volumes.
var lessons = map[string]Lesson{
	"brew": {
		Topgrade: "topgrade's brew step runs brew update and brew upgrade for formulae and casks, following topgrade's own config. It does not apply omega's free-space check.",
		Mole:     "Mole does not upgrade Homebrew. mo update updates Mole itself. mo clean deletes caches; it is not a package upgrade.",
		Omega:    "The brew catalogue step runs brew update and then upgrades formulae and casks only when at least 10 GB are free. Casks whose app is gone are named and left out. Self-updating casks are the separate brew-greedy step.",
		Why:      "omega's brew step is one catalogue step with a disk guard and a narrower cask set, not a full topgrade run and not a Mole cleanup.",
	},
	"apt": {
		Topgrade: "topgrade's apt step refreshes package lists and upgrades what is installed, usually with sudo. Removing unused packages is not that step.",
		Mole:     "Mole is a macOS cleaner. It has no apt step.",
		Omega:    "The Linux apt step runs sudo apt-get update and a non-interactive apt-get upgrade that keeps edited configuration files and does not remove packages. Orphaned packages are the separate apt-autoremove step.",
		Why:      "omega splits upgrade and autoremove so a routine update does not remove packages, and it does not pretend Mole covers apt.",
	},
	"trash": trashLesson,
	"clean": trashLesson,
	"docker": {
		Topgrade: "topgrade's containers step can prune Docker data. omega's own topgrade catalogue step leaves that containers step out while Docker is not running.",
		Mole:     "Mole does not prune images, containers or volumes.",
		Omega:    "The docker step runs docker system prune -a -f: stopped containers, unused networks, unused images and the build cache. It does not delete volumes. Volumes are docker-volumes, which always asks. docker-images-all is the separate unused-image prune. The laptop profile skips docker, docker-images-all and simulators.",
		Why:      "omega keeps volume deletion and the full image prune as their own confirmed steps, instead of one topgrade containers pass or a Mole clean.",
	},
}

var trashLesson = Lesson{
	Topgrade: "topgrade updates software. Emptying the Trash is not one of its standard steps.",
	Mole:     "mo clean is a broad cleanup: caches, logs and the Trash are among its targets. It is not a single removal of ~/.Trash.",
	Omega:    "The trash step only empties ~/.Trash on macOS or ~/.local/share/Trash on Linux. omega clean runs the clean steps of the catalogue, not mo clean. A scheduled run skips trash and recycle-bin because the Trash is where omega keeps what it removed. The ci profile writes those ids into skip_steps when the run is not already scheduled.",
	Why:      "omega's trash step is only the bin, and it stays off when nobody is watching, so a clean run can still put files back. That is narrower than mo clean and is not a topgrade step.",
}
