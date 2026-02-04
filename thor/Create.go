package thor

import "os"

type File struct {
	file *os.File
}

func Create(name string) (File, error) {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return File{}, err
	}

	f := File{
		file: file,
	}

	return f, nil

}
