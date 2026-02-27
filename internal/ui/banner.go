package ui

import (
	"fmt"
	"io"
)

const successBanner = "" +
	" _____ _____    _____ _____ _____ _____ _____ __    \n" +
	"|  |  |  |  |  |_   _|  |  |   | |   | |   __|  |   \n" +
	"|  |  |    -|    | | |  |  | | | | | | |   __|  |__ \n" +
	" \\___/|__|__|    |_| |_____|_|___|_|___|_____|_____|\n"

func ShowSuccessLog(w io.Writer) {
	fmt.Fprintln(w)
	fmt.Fprint(w, successBanner)
	fmt.Fprintln(w)
}
