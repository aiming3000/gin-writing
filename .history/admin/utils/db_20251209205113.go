package utils

import (
	"fmt"
	"gin-writing/admin/conf"
)

// GetMysqlConnectionString 构建 MySQL 连接字符串
func GetMysqlConnectionString() string {
	mysqlConf := conf.Config.Mysql
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", 
		mysqlConf.Username, 
		mysqlConf.Password, 
		mysqlConf.Path, 
		mysqlConf.Port, 
		mysqlConf.DbName, 
		mysqlConf.Config)
}

// GetRedisAddress 获取 Redis 地址
func GetRedisAddress() string {
	return conf.Config.Redis.Addr
}