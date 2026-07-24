import React, { useState } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import {
  Layout,
  Menu,
  Avatar,
  Dropdown,
  Space,
  Typography,
} from 'antd';
import {
  UserOutlined,
  TeamOutlined,
  LogoutOutlined,
  DatabaseOutlined,
  ClusterOutlined,
  ApiOutlined,
  AppstoreOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '../../store/authStore';
import './MainLayout.css';

const { Header, Sider, Content } = Layout;
const { Text } = Typography;

const MainLayout: React.FC = () => {
  const [collapsed, setCollapsed] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { user, logout, isAdmin } = useAuthStore();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const userMenuItems = [
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: 'Logout',
      onClick: handleLogout,
    },
  ];

  const menuItems = [
    {
      key: '/kafka',
      icon: <DatabaseOutlined />,
      label: 'Kafka',
    },
    {
      key: '/elasticsearch',
      icon: <ClusterOutlined />,
      label: 'Elasticsearch',
    },
    {
      key: '/zookeeper',
      icon: <ApiOutlined />,
      label: 'ZooKeeper',
    },
    {
      key: '/redis',
      icon: <AppstoreOutlined />,
      label: 'Redis',
    },
    ...(isAdmin()
      ? [
          {
            key: '/users',
            icon: <TeamOutlined />,
            label: 'User Management',
          },
        ]
      : []),
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div className="logo">
          <DatabaseOutlined style={{ fontSize: 24, color: '#fff' }} />
          {!collapsed && <span>Midware Mgmt</span>}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header className="header">
          <div className="header-content">
            <Text strong style={{ fontSize: 18, color: '#fff' }}>
              Middleware Management Platform
            </Text>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <Space style={{ cursor: 'pointer' }}>
                <Avatar icon={<UserOutlined />} />
                <Text style={{ color: '#fff' }}>{user?.username}</Text>
              </Space>
            </Dropdown>
          </div>
        </Header>
        <Content className="content">
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
};

export default MainLayout;
