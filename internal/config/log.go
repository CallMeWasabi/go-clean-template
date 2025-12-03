package config

import log "github.com/sirupsen/logrus"

func InitLog(level string) {
	log.SetFormatter(&log.TextFormatter{
		ForceColors:     true,
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
	log.SetLevel(getLoggerLevel(level))
	log.SetReportCaller(true)
}

func getLoggerLevel(level string) log.Level {
	switch level {
	case "DEBUG":
		return log.DebugLevel
	case "TRACE":
		return log.TraceLevel
	default:
		return log.InfoLevel
	}
}
