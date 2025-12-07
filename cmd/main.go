package main

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func main() {
	textString := "Hello World!"
	captionString := "Hey!"

	_, err := windows.MessageBox(windows.HWND(0), windows.StringToUTF16Ptr(textString), windows.StringToUTF16Ptr(captionString), windows.MB_OK)

	if err != nil {
		fmt.Println("Something's wrong I can feel it...")
		fmt.Println(err.Error())
	}

	fmt.Println("Messagebox called...")
}
