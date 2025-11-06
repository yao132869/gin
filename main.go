package main

import (
	"github.com/gin-gonic/gin" //引入包
)

func sayhello(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "hello golang",
	})
}
func main() {
	r := gin.Default()        // 建立链接
	r.GET("/hello", sayhello) //请求右边为返回
	r.Run(":9090")            //运行
}
