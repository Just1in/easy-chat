/*
封装sail库的功能，实现配置服务器的接口
*/

package configserver

import (
	"encoding/json"
	"fmt"
	"github.com/HYY-yu/sail-client"
)

type OnChange func([]byte) error

type ConfigServer interface {
	Build() error
	SetOnChange(OnChange)           // 配置中心更新后触发，一般就是优雅关闭旧程序，准备重启使用新配置
	FromJsonBytes() ([]byte, error) // 返回配置信息为json格式的字节数组
	//Error() error
}

// 规定的配置属性
type Config struct {
	ETCDEndpoints  string `toml:"etcd_endpoints"` // 逗号分隔的ETCD地址，0.0.0.0:2379,0.0.0.0:12379,0.0.0.0:22379
	ProjectKey     string `toml:"project_key"`
	Namespace      string `toml:"namespace"`
	Configs        string `toml:"configs"`
	ConfigFilePath string `toml:"config_file_path"` // 本地配置文件存放路径，空代表不存储本都配置文件
	LogLevel       string `toml:"log_level"`        // 日志级别(DEBUG\INFO\WARN\ERROR)，默认 WARN
}

// 默认的接口实现
type Sail struct {
	*sail.Sail
	sail.OnConfigChange
	cfg *Config
}

func NewSail(cfg *Config) *Sail {
	return &Sail{cfg: cfg}
}

func (s *Sail) Build() error {
	var opts []sail.Option
	if s.OnConfigChange != nil {
		opts = append(opts, sail.WithOnConfigChange(s.OnConfigChange))
	}
	s.Sail = sail.New(&sail.MetaConfig{
		ETCDEndpoints:  s.cfg.ETCDEndpoints,
		ProjectKey:     s.cfg.ProjectKey,
		Namespace:      s.cfg.Namespace,
		Configs:        s.cfg.Configs,
		ConfigFilePath: s.cfg.ConfigFilePath, // 在etcd中加载的配置文件生成的目录地址
		LogLevel:       s.cfg.LogLevel,
	}, opts...)
	return s.Sail.Err()
}

func (s *Sail) SetOnChange(f OnChange) {
	s.OnConfigChange = func(configFileKey string, sail *sail.Sail) {
		data, err := s.fromJsonBytes(sail)
		if err != nil {
			fmt.Println(err)
			return
		}

		// 调用更改方法
		if err = f(data); err != nil {
			fmt.Println("Config file OnChange fail, err is ", err)
		}
	}
}

func (s *Sail) FromJsonBytes() ([]byte, error) {
	if err := s.Pull(); err != nil {
		return nil, err
	}
	return s.fromJsonBytes(s.Sail)
}

func (s *Sail) fromJsonBytes(sail *sail.Sail) ([]byte, error) {
	v, err := sail.MergeVipers()
	if err != nil {
		return nil, err
	}
	// 返回map类型的配置信息
	data := v.AllSettings()
	return json.Marshal(data)
}
