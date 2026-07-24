package migrations

import (
	"log"

	"github.com/kubendorphin/midware-mgmt/internal/model"
	"github.com/kubendorphin/midware-mgmt/internal/util"
	"gorm.io/gorm"
)

// AutoMigrate runs all database migrations
func AutoMigrate(db *gorm.DB) error {
	// Migrate schemas
	if err := db.AutoMigrate(
		&model.User{},
		&model.Permission{},
		&model.UserPermission{},
		&model.KafkaCluster{},
		&model.ElasticsearchCluster{},
		&model.ZookeeperCluster{},
		&model.RedisCluster{},
	); err != nil {
		return err
	}

	log.Println("Database migration completed")

	// Seed default data
	return seedDefaultData(db)
}

func seedDefaultData(db *gorm.DB) error {
	// Check if admin user already exists
	var count int64
	if err := db.Model(&model.User{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		// Create default admin user
		passwordHash, err := util.HashPassword("admin")
		if err != nil {
			return err
		}

		adminUser := &model.User{
			Username:     "admin",
			PasswordHash: passwordHash,
			Role:         "admin",
		}

		if err := db.Create(adminUser).Error; err != nil {
			return err
		}

		log.Println("Default admin user created (username: admin, password: admin)")
	}

	// Seed permissions
	if err := seedPermissions(db); err != nil {
		return err
	}

	return nil
}

func seedPermissions(db *gorm.DB) error {
	permissions := []model.Permission{
		// Kafka permissions
		{Code: "kafka.cluster.create", Name: "Create Kafka Cluster", Category: "kafka", Description: "Create new Kafka cluster"},
		{Code: "kafka.cluster.edit", Name: "Edit Kafka Cluster", Category: "kafka", Description: "Edit Kafka cluster configuration"},
		{Code: "kafka.cluster.delete", Name: "Delete Kafka Cluster", Category: "kafka", Description: "Delete Kafka cluster"},
		{Code: "kafka.topic.create", Name: "Create Kafka Topic", Category: "kafka", Description: "Create new Kafka topic"},
		{Code: "kafka.topic.edit", Name: "Edit Kafka Topic", Category: "kafka", Description: "Edit Kafka topic configuration"},
		{Code: "kafka.topic.delete", Name: "Delete Kafka Topic", Category: "kafka", Description: "Delete Kafka topic"},
		{Code: "kafka.consumer_group.delete", Name: "Delete Consumer Group", Category: "kafka", Description: "Delete Kafka consumer group"},
		{Code: "kafka.consumer_group.reset", Name: "Reset Consumer Group Offset", Category: "kafka", Description: "Reset Kafka consumer group offset"},

		// Elasticsearch permissions
		{Code: "elasticsearch.cluster.create", Name: "Create ES Cluster", Category: "elasticsearch", Description: "Create new Elasticsearch cluster"},
		{Code: "elasticsearch.cluster.edit", Name: "Edit ES Cluster", Category: "elasticsearch", Description: "Edit Elasticsearch cluster configuration"},
		{Code: "elasticsearch.cluster.delete", Name: "Delete ES Cluster", Category: "elasticsearch", Description: "Delete Elasticsearch cluster"},
		{Code: "elasticsearch.index.create", Name: "Create ES Index", Category: "elasticsearch", Description: "Create new Elasticsearch index"},
		{Code: "elasticsearch.index.edit", Name: "Edit ES Index", Category: "elasticsearch", Description: "Edit Elasticsearch index settings"},
		{Code: "elasticsearch.index.delete", Name: "Delete ES Index", Category: "elasticsearch", Description: "Delete Elasticsearch index"},

		// ZooKeeper permissions
		{Code: "zookeeper.cluster.create", Name: "Create ZK Cluster", Category: "zookeeper", Description: "Create new ZooKeeper cluster"},
		{Code: "zookeeper.cluster.edit", Name: "Edit ZK Cluster", Category: "zookeeper", Description: "Edit ZooKeeper cluster configuration"},
		{Code: "zookeeper.cluster.delete", Name: "Delete ZK Cluster", Category: "zookeeper", Description: "Delete ZooKeeper cluster"},
		{Code: "zookeeper.node.create", Name: "Create ZNode", Category: "zookeeper", Description: "Create new ZooKeeper node"},
		{Code: "zookeeper.node.edit", Name: "Edit ZNode", Category: "zookeeper", Description: "Edit ZooKeeper node data"},
		{Code: "zookeeper.node.delete", Name: "Delete ZNode", Category: "zookeeper", Description: "Delete ZooKeeper node"},

		// Redis permissions
		{Code: "redis.cluster.create", Name: "Create Redis Cluster", Category: "redis", Description: "Create new Redis cluster"},
		{Code: "redis.cluster.edit", Name: "Edit Redis Cluster", Category: "redis", Description: "Edit Redis cluster configuration"},
		{Code: "redis.cluster.delete", Name: "Delete Redis Cluster", Category: "redis", Description: "Delete Redis cluster"},
		{Code: "redis.key.create", Name: "Create Redis Key", Category: "redis", Description: "Create new Redis key"},
		{Code: "redis.key.edit", Name: "Edit Redis Key", Category: "redis", Description: "Edit Redis key value"},
		{Code: "redis.key.delete", Name: "Delete Redis Key", Category: "redis", Description: "Delete Redis key"},
	}

	for _, perm := range permissions {
		// Check if permission already exists
		var count int64
		if err := db.Model(&model.Permission{}).Where("code = ?", perm.Code).Count(&count).Error; err != nil {
			return err
		}

		if count == 0 {
			if err := db.Create(&perm).Error; err != nil {
				return err
			}
		}
	}

	log.Println("Permissions seeded successfully")
	return nil
}
