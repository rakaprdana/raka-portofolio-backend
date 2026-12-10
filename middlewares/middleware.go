package middlewares

import (
	"net/http"
	"raka-portofolio-backend/common/responses"
	"raka-portofolio-backend/constants"
	constErr "raka-portofolio-backend/constants/errors"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func HandlePanic() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logrus.Errorf("Recoverd from panic error: %v", r)
				ctx.JSON(http.StatusInternalServerError, responses.Response{
					Status:  constants.Error,
					Message: constErr.ErrInternalServerError,
				})
				ctx.Abort()
			}
		}()
		ctx.Next()
	}
}
