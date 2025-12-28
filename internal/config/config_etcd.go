package config

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

var etcdClient *clientv3.Client

// loadFromEtcd 从 etcd 加载配置
func loadFromEtcd(base BaseConfig) (*Config, error) {
	// 1. 建立 etcd 连接
	var err error
	etcdClient, err = clientv3.New(clientv3.Config{
		Endpoints:   []string{fmt.Sprintf("%s:%d", base.EtcdHost, base.EtcdPort)},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("etcd connect failed: %w", err)
	}

	// 2. 读取配置
	key := fmt.Sprintf("/%s/%s", base.AppName, base.AppEnv)
	config, err := fetchConfigFromEtcd(key)
	if err != nil {
		return nil, err
	}

	// 3. 启动 watch 热更新 goroutine
	go watchConfigChanges(key)

	return config, nil
}

// fetchConfigFromEtcd 从 etcd 获取配置
func fetchConfigFromEtcd(key string) (*Config, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := etcdClient.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("etcd get failed: %w", err)
	}

	if len(resp.Kvs) == 0 {
		return nil, fmt.Errorf("config not found in etcd: %s", key)
	}

	var config Config
	if err := json.Unmarshal(resp.Kvs[0].Value, &config); err != nil {
		return nil, fmt.Errorf("config unmarshal failed: %w", err)
	}

	return &config, nil
}

// watchConfigChanges 监听 etcd 配置变化，实现热更新
func watchConfigChanges(key string) {
	watchChan := etcdClient.Watch(context.Background(), key)
	for resp := range watchChan {
		for _, event := range resp.Events {
			if event.Type == clientv3.EventTypePut {
				var config Config
				if err := json.Unmarshal(event.Kv.Value, &config); err != nil {
					log.Printf("[config] failed to unmarshal updated config: %v", err)
					continue
				}
				setConfig(&config)
				log.Printf("[config] configuration reloaded from etcd")
			}
		}
	}
}

// CloseEtcd 关闭 etcd 连接 (在程序退出时调用)
func CloseEtcd() error {
	if etcdClient != nil {
		return etcdClient.Close()
	}
	return nil
}
