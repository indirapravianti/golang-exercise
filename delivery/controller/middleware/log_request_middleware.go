package middleware

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/indirapravianti/config"
	"github.com/indirapravianti/model"
	"github.com/sirupsen/logrus"
)

func LogRequestMiddleware(logger *logrus.Logger) gin.HandlerFunc {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	file, err := os.OpenFile(cfg.LogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	logger.SetOutput(file)

	return func(ctx *gin.Context) {

		startTime := time.Now()
		ctx.Next()
		endTime := time.Now().Sub(startTime)

		requestLog := model.RequestLog{
			StartTime:    startTime,
			EndTime:      endTime,
			StatusCode:   ctx.Writer.Status(),
			ClientAIP:    ctx.ClientIP(),
			Method:       ctx.Request.Method,
			RelativePath: ctx.Request.URL.Path,
			UserAgent:    ctx.Request.UserAgent(),
		}

		switch {
		case ctx.Writer.Status() >= 500:
			logger.Error(requestLog)
		case ctx.Writer.Status() >= 400:
			logger.Warn(requestLog)
		default:
			logger.Info(requestLog) // 100...200...300
		}
	}
}
