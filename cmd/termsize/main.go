package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func main() {
	type winsize struct {
		Row, Col       uint16
		Xpixel, Ypixel uint16
	}
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(os.Stdout.Fd()),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 {
		fmt.Printf("error: %v\n", errno)
		os.Exit(1)
	}
	fmt.Printf("Cols=%d Rows=%d PixelW=%d PixelH=%d\n", ws.Col, ws.Row, ws.Xpixel, ws.Ypixel)
	if ws.Col > 0 && ws.Xpixel > 0 {
		fmt.Printf("CellW=%.1f CellH=%.1f\n", float64(ws.Xpixel)/float64(ws.Col), float64(ws.Ypixel)/float64(ws.Row))
	}
}
