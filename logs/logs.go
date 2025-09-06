package logs

import (
	"fmt"

	"go.uber.org/zap/zapcore"
)

func Debug(message string, field ...zapcore.Field) {
	fmt.Println("messageDebug : ", message)
	for _, f := range field {
		fmt.Println("Field:", f)
	}
}

func Error(message interface{}, field ...zapcore.Field) {
	fmt.Println("messageError : ", message)
	for _, f := range field {
		fmt.Println("Field:", f)
	}
}
