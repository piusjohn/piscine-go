package main

import "github.com/01-edu/z01"

// Define DoorState constants
const (
	CLOSE = iota
	OPEN
)

// Define the Door struct
type Door struct {
	state int
}

// PrintStr prints a string followed by a newline
func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

// OpenDoor sets the door's state to OPEN and prints a message
func OpenDoor(ptrDoor *Door) bool {
	PrintStr("Door Opening...")
	ptrDoor.state = OPEN
	return true
}

// CloseDoor sets the door's state to CLOSE and prints a message
func CloseDoor(ptrDoor *Door) bool {
	PrintStr("Door Closing...")
	ptrDoor.state = CLOSE
	return true
}

// IsDoorOpen checks if the door is open and prints a message
func IsDoorOpen(door Door) bool {
	PrintStr("is the Door opened ?")
	return door.state == OPEN
}

// IsDoorClose checks if the door is closed and prints a message
func IsDoorClose(ptrDoor *Door) bool {
	PrintStr("is the Door closed ?")
	return ptrDoor.state == CLOSE
}

// main controls the door logic
func main() {
	door := &Door{}

	OpenDoor(door)
	if IsDoorClose(door) {
		OpenDoor(door)
	}
	if IsDoorOpen(*door) {
		CloseDoor(door)
	}
	if door.state == OPEN {
		CloseDoor(door)
	}
}
