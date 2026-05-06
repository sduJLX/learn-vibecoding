import { App as AntdApp, Typography } from 'antd';

function App() {
  return (
    <AntdApp>
      <main className="app-shell">
        <Typography.Title level={1}>VibeDesk</Typography.Title>
        <Typography.Paragraph>
          Frontend skeleton is ready. Business pages will be added in later steps.
        </Typography.Paragraph>
      </main>
    </AntdApp>
  );
}

export default App;
