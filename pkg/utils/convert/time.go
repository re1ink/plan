package convert

import "time"

func TimeFormat(timestamp int64, layout string) string {
	t := time.UnixMilli(timestamp)
	return t.Format(layout)
}

func TimeFormat10(timestamp int64) string {
	return TimeFormat(timestamp, "2006-01-02")
}
