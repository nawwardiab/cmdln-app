package main

import (
	"flag"
	"fmt"
	"os"

	"cmdln-app/utils"
)

func main() {


	recursive := flag.Bool("r", false, "display directory contents recursively")
	flag.Parse()

	args := flag.Args()

	if len(args) != 1 {
		fmt.Println("Usage: Programname <path argument>")
		fmt.Println("example: Programname /home/projects")
	}

	path := args[0]
	info, err := os.Stat(path)
	if err != nil {
		fmt.Println("Error:", err)
		return
		} 

	if info.IsDir(){
			fmt.Println("Files in Directory", path)
			utils.GetFilesInDir(path, *recursive, 0)
	} else {
			utils.GetFileInfo(info)
	}
	
}


