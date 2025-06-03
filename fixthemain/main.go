package piscine

import "piscine/z01"

// Door struct definition
type Door struct {
	state string
}

// Constants for door states
const (
	OPEN  = "open"
	CLOSE = "close"
)

// PrintStr function to print strings
func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// OpenDoor function to set the door state to OPEN
func OpenDoor(ptrDoor *Door) {
	ptrDoor.state = OPEN
	PrintStr("Door Opening...\n")
}

// CloseDoor function to set the door state to CLOSE
func CloseDoor(ptrDoor *Door) bool {
	PrintStr("Door Closing...\n")
	ptrDoor.state = CLOSE
	return true
}

// IsDoorOpen function to check if the door is OPEN
func IsDoorOpen(ptrDoor *Door) bool {
	PrintStr("Is the Door opened ?\n")
	return ptrDoor.state == OPEN
}

// IsDoorClose function to check if the door is CLOSE
func IsDoorClose(ptrDoor *Door) bool {
	PrintStr("Is the Door closed ?\n")
	return ptrDoor.state == CLOSE
}

func main() {
	// Create a door object
	door := &Door{}

	// Open the door and check the state
	OpenDoor(door)
	if IsDoorClose(door) {
		OpenDoor(door)
	}
	if IsDoorOpen(door) {
		CloseDoor(door)
	}
	if door.state == OPEN {
		CloseDoor(door)
	}
}
