package main

import (
	"jhi/src/global"
	"jhi/src/initialize"
)

func main() {
	// 初始化
	initialize.Init()

	// 工程进入前夕，释放资源
	defer initialize.Eve()

	//// 运行服务
	//routerg.RunServer()
	global.Log.Infof("程序运行完成！")
}
