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

func LoadServer(file *ini.File) {
	AppMode = file.Section("service").Key("AppMode").String()
	HttpPort = file.Section("service").Key("HttpPort").String()
}

func LoadMysqlData(file *ini.File) {
	Db = file.Section("mysql").Key("Db").String()
	DbHost = file.Section("mysql").Key("DbHost").String()
	DbPort = file.Section("mysql").Key("DbPort").String()
	DbUser = file.Section("mysql").Key("DbUser").String()
	DbPassWord = file.Section("mysql").Key("DbPassWord").String()
	DbName = file.Section("mysql").Key("DbName").String()
}

func LoadQiniu(file *ini.File) {
	AccessKey = file.Section("qiniu").Key("AccessKey").String()
	SerectKey = file.Section("qiniu").Key("SerectKey").String()
	Bucket = file.Section("qiniu").Key("Bucket").String()
	QiniuServer = file.Section("qiniu").Key("QiniuServer").String()
}

func LoadEmail(file *ini.File) {
	ValidEmail = file.Section("email").Key("ValidEmail").String()
	SmtpHost = file.Section("email").Key("SmtpHost").String()
	SmtpEmail = file.Section("email").Key("SmtpEmail").String()
	SmtpPass = file.Section("email").Key("SmtpPass").String()
}

func LoadEs(file *ini.File) {
	EsHost = file.Section("es").Key("EsHost").String()
	EsPort = file.Section("es").Key("EsPort").String()
	EsIndex = file.Section("es").Key("EsIndex").String()
}

// LoadLog 加载日志配置
func LoadLog(file *ini.File) {
	LogPath = file.Section("log").Key("LogPath").String()
	LogLevel = file.Section("log").Key("LogLevel").String()
}

// LoadWechat 加载微信配置
func LoadWechat(file *ini.File) {
	WechatAppID = file.Section("wechat").Key("AppID").String()
	WechatAppSecret = file.Section("wechat").Key("AppSecret").String()
}

// LoadDeepseek 加载DeepSeek配置
func LoadDeepseek(file *ini.File) {
	DeepseekApikey = file.Section("deepseek").Key("DeepseekApiKey").String()
	DeepseekAPIURL = file.Section("deepseek").Key("DeepseekApiUrl").String()
	DeepseekModel = file.Section("deepseek").Key("DeepseekModel").String()
}