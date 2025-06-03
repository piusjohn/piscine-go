package piscine

// Door struct definition
type Door struct {
	state string
}

// Constants for door states
const (
	OPEN  = "open"
	CLOSE = "close"
)

// OpenDoor function to set the door state to OPEN
func OpenDoor(ptrDoor *Door) {
	ptrDoor.state = OPEN
	// Printing directly using a simplified format
	println("Door Opening...")
}

// CloseDoor function to set the door state to CLOSE
func CloseDoor(ptrDoor *Door) bool {
	println("Door Closing...")
	ptrDoor.state = CLOSE
	return true
}

// IsDoorOpen function to check if the door is OPEN
func IsDoorOpen(ptrDoor *Door) bool {
	println("Is the Door opened ?")
	return ptrDoor.state == OPEN
}

// IsDoorClose function to check if the door is CLOSE
func IsDoorClose(ptrDoor *Door) bool {
	println("Is the Door closed ?")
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
