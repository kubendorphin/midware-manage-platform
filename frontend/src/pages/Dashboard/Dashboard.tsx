import React from 'react';
import { Result, Button } from 'antd';
import { useNavigate } from 'react-router-dom';

const Dashboard: React.FC = () => {
  const navigate = useNavigate();

  return (
    <Result
      status="info"
      title="Welcome to Middleware Management Platform"
      subTitle="Select a service from the sidebar to get started."
      extra={
        <Button type="primary" onClick={() => navigate('/kafka')}>
          Go to Kafka
        </Button>
      }
    />
  );
};

export default Dashboard;
