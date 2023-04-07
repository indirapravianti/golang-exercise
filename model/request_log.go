package model

import "time"

type RequestLog struct {
	StartTime    time.Time
	EndTime      time.Duration
	StatusCode   int
	ClientAIP    string
	Method       string
	RelativePath string
	UserAgent    string
}
