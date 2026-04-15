package helper

func ResponseError(message string) map[string]string {
	return map[string]string{
		"message": message,
	}
}
