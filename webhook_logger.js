#!/usr/bin/env node

// Simple webhook logger to see what Recall.ai sends
const express = require('express');
const app = express();

app.use(express.json());

// Log all webhook requests
app.post('/webhook/*', (req, res) => {
  console.log('\n🔔 Recall.ai Webhook Received:');
  console.log('=================================');
  console.log('Headers:', JSON.stringify(req.headers, null, 2));
  console.log('Body:', JSON.stringify(req.body, null, 2));
  console.log('=================================\n');
  
  res.status(200).json({ status: 'received' });
});

const PORT = process.env.PORT || 3001;
app.listen(PORT, () => {
  console.log(`🚀 Webhook logger running on port ${PORT}`);
  console.log(`📡 Expose this with: ngrok http ${PORT}`);
});
