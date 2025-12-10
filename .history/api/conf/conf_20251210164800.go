package conf

import (
	"fmt"
	"gin-writing/model"
	"strings"
	"path/filepath"
	"os"

	"gopkg.in/ini.v1"
)

var (
	AppMode  string
	HttpPort string

	Db         string
	DbHost     string
	DbPort     string
	DbUser     string
	DbPassWord string
	DbName     string

	AccessKey   string
	SerectKey   string
	Bucket      string
	QiniuServer string

	ValidEmail string
	SmtpHost   string
	SmtpEmail  string
	SmtpPass   string

	EsHost  string
	EsPort  string
	EsIndex string
	
	// 日志配置
	LogPath string
	LogLevel string
	
	// 微信配置
	WechatAppID     string
	WechatAppSecret string
	
	//deepseek配置
	DeepseekApikey string
	DeepseekAPIURL string
	DeepseekModel  string
)

func Init() {
	// 获取当前工作目录
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Println("获取当前目录失败:", err)
		currentDir = "."
	}
	
	// 构建配置文件路径
	configPath := filepath.Join(currentDir, "api", "conf", "config.ini")
	fmt.Println("尝试加载配置文件:", configPath)
	
	//从本地读取环境变量
	file, err := ini.Load(configPath)
	if err != nil {
		fmt.Println("配置文件读取错误，请检查文件路径:", err)
		return
	}
	LoadServer(file)
	LoadMysqlData(file)
	LoadLog(file)
	LoadWechat(file)
	LoadDeepseek(file)
	// LoadQiniu(file)
	// LoadEmail(file)
	// LoadEs(file)
	// if err := LoadLocales("conf/locales/zh-cn.yaml"); err != nil {
	// 	logging.Info(err) //日志内容
	// 	panic(err)
	// }
	//MySQL
	pathRead := strings.Join([]string{DbUser, ":", DbPassWord, "@tcp(", DbHost, ":", DbPort, ")/", DbName, "?charset=utf8&parseTime=true"}, "")
	pathWrite := strings.Join([]string{DbUser, ":", DbPassWord, "@tcp(", DbHost, ":", DbPort, ")/", DbName, "?charset=utf8&parseTime=true"}, "")
	model.Database(pathRead, pathWrite)
	//esConn := "http://"+EsHost+":"+EsPort //TODO 读取ES配置
	//model.EsInit(esConn)
}