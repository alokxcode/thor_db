package thor

func (db *File) Write(data string) (int, error) {
	n, err := db.file.WriteString(data)
	if err != nil {
		return 0, err
	}
	return n, nil
}
