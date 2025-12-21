package wc

func CountBytes(bytes []byte) int {
	count := len(bytes)
	return count
}

func CountLines(bytes []byte) int {
	count := 0

	for _, byte := range bytes {
		if byte == '\n' {
			count++
		}
	}

	return count
}
