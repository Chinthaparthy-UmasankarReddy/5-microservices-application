const express = require('express');
const jwt = require('jsonwebtoken');
const client = require('prom-client');

const app = express();
app.use(express.json());

// Initialize Prometheus registry configuration metrics
const collectDefaultMetrics = client.collectDefaultMetrics;
collectDefaultMetrics({ register: client.register });

const loginCounter = new client.Counter({
  name: 'login_attempts_total',
  help: 'Total tracking of user authentication request workflows',
  labelNames: ['status']
});

const JWT_SECRET = process.env.JWT_SECRET || 'backup-local-dev-key-12345';

app.get('/metrics', async (req, res) => {
  res.set('Content-Type', client.register.contentType);
  res.end(await client.register.metrics());
});

app.post('/api/v1/auth/login', (req, res) => {
  const { username, password } = req.body;

  // Simple runtime mock assertion loop
  if (username === 'admin' && password === 'password123') {
    loginCounter.inc({ status: 'success' });
    
    const token = jwt.sign(
      { user: username, roles: ['CUSTOMER_PRO'] }, 
      JWT_SECRET, 
      { expiresIn: '1h' }
    );

    return res.status(200).json({
      authenticated: true,
      token: `Bearer ${token}`
    });
  }

  loginCounter.inc({ status: 'failure' });
  return res.status(401).json({ error: 'Invalid user infrastructure credentials' });
});

app.listen(8080, () => {
  console.log('Login service active on port 8080');
});