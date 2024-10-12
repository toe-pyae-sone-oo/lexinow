package logutil

const (
	maxLength = 100
)

func Truncate(msg string) string {
	return msg[:min(len(msg), maxLength)]
}
