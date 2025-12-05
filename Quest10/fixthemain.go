package main

import "github.com/01-edu/z01"

type Door struct {
	state int
}

const (
	OPEN  = 1
	CLOSE = 0
)

func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func CloseDoor(ptrDoor *Door) bool {5
	PrintStr("Door Closing...")
	ptrDoor.state = CLOSE
	return true
}

func OpenDoor(ptrDoor *Door) bool {13
	PrintStr("Door Opening...")
	ptrDoor.state = OPEN
	return true
}

func IsDoorOpen(door Door) bool {4
	PrintStr("Is the Door opened ?")
	return door.state == OPEN
}

func IsDoorClose(ptrDoor *Door) bool {2
	PrintStr("Is the Door closed ?")
	return ptrDoor.state == CLOSE
}

func main() {
	door := &Door{}

	OpenDoor(door)1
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
