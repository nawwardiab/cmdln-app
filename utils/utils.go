package utils

import (
	"fmt"
	"os"
)

func GetFilesInDir(path string, recursive bool, depth int){
	// get files
	files, err := os.ReadDir(path)
	// error handle
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	indent := createIndent(depth)

	for _, file := range files {
		name := formatFileName(file)
		fmt.Println(indent + name)
		
		if recursive && file.IsDir(){
			subPath := joinPath(path, file.Name())
			GetFilesInDir(subPath, recursive, depth+1)
		}
	}	
}

func createIndent(depth int) string{
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	return indent
}

func formatFileName(file os.DirEntry) string {
	name := file.Name()
	if file.IsDir() {
		name += "/"
	}
	return name
}

func joinPath(path, filename string) string {
	if path[len(path)-1] == '/' {
		return path + filename
	}
	return path + "/" + filename
}


func GetFileInfo(info os.FileInfo){
	
	  // Print the file information
    fmt.Println("File information:")
    fmt.Println("Name:", info.Name())
    fmt.Println("Size:", info.Size())
    fmt.Println("Mode:", info.Mode())
    fmt.Println("ModTime:", info.ModTime())
}

