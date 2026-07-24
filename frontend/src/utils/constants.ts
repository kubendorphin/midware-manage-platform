// API base URL
export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

// Token storage key
export const TOKEN_KEY = 'midware_mgmt_token';

// API endpoints
export const API_ENDPOINTS = {
  AUTH: {
    LOGIN: '/auth/login',
  },
  USERS: {
    LIST: '/api/users',
    CREATE: '/api/users',
    GET: (id: number) => `/api/users/${id}`,
    UPDATE: (id: number) => `/api/users/${id}`,
    DELETE: (id: number) => `/api/users/${id}`,
    PERMISSIONS: (id: number) => `/api/users/${id}/permissions`,
  },
  KAFKA: {
    CLUSTERS: '/api/kafka/clusters',
    // More endpoints to be added
  },
  ELASTICSEARCH: {
    CLUSTERS: '/api/elasticsearch/clusters',
    // More endpoints to be added
  },
  ZOOKEEPER: {
    CLUSTERS: '/api/zookeeper/clusters',
    // More endpoints to be added
  },
  REDIS: {
    CLUSTERS: '/api/redis/clusters',
    // More endpoints to be added
  },
};
