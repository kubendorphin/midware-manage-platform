package model

import (
	"time"
)

// KafkaCluster represents a Kafka cluster configuration
type KafkaCluster struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null;size:100" json:"name"`
	Brokers   string    `gorm:"not null;type:text" json:"brokers"` // JSON array: ["host1:9092"]
	AuthType  string    `gorm:"not null;size:20" json:"auth_type"` // 'PLAINTEXT', 'SASL_PLAIN', etc.
	Username  string    `gorm:"size:100" json:"username,omitempty"`
	Password  string    `gorm:"size:255" json:"password,omitempty"`
	CACert    string    `gorm:"type:text" json:"ca_cert,omitempty"` // TLS CA certificate
	OwnerID   uint      `gorm:"not null;index" json:"owner_id"`
	Owner     User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ElasticsearchCluster represents an Elasticsearch cluster configuration
type ElasticsearchCluster struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"not null;size:100" json:"name"`
	Nodes           string    `gorm:"not null;type:text" json:"nodes"` // JSON array: ["http://host1:9200"]
	Username        string    `gorm:"size:100" json:"username,omitempty"`
	Password        string    `gorm:"size:255" json:"password,omitempty"`
	SkipTLSVerify   bool      `gorm:"default:false" json:"skip_tls_verify"`
	OwnerID         uint      `gorm:"not null;index" json:"owner_id"`
	Owner           User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ZookeeperCluster represents a ZooKeeper cluster configuration
type ZookeeperCluster struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"not null;size:100" json:"name"`
	Servers    string    `gorm:"not null;type:text" json:"servers"` // JSON array: ["host1:2181"]
	AuthScheme string    `gorm:"size:20" json:"auth_scheme,omitempty"` // 'digest' for DIGEST-MD5
	AuthData   string    `gorm:"size:255" json:"auth_data,omitempty"` // 'username:password'
	OwnerID    uint      `gorm:"not null;index" json:"owner_id"`
	Owner      User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// RedisCluster represents a Redis cluster configuration
type RedisCluster struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"not null;size:100" json:"name"`
	Mode       string    `gorm:"not null;size:20" json:"mode"` // 'cluster', 'sentinel', 'replication', 'standalone'
	Addresses  string    `gorm:"not null;type:text" json:"addresses"` // JSON array: ["host1:6379"]
	Password   string    `gorm:"size:255" json:"password,omitempty"`
	MasterName string    `gorm:"size:100" json:"master_name,omitempty"` // for sentinel mode
	Database   int       `gorm:"default:0" json:"database"` // for standalone/replication
	OwnerID    uint      `gorm:"not null;index" json:"owner_id"`
	Owner      User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
