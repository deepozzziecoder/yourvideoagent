# Google Cloud Always Free Deployment Guide

## Prerequisites

1. Google Cloud account (free tier)
2. `gcloud` CLI installed and authenticated
3. Your application code ready

## Step 1: Initial Setup

1. **Update the deployment script:**
   ```bash
   # Edit deploy-gcp-free.sh and set your project ID
   PROJECT_ID="your-actual-project-id"
   ```

2. **Run the deployment script:**
   ```bash
   chmod +x deploy-gcp-free.sh
   ./deploy-gcp-free.sh
   ```

## Step 2: Application Setup

1. **SSH into your instance:**
   ```bash
   gcloud compute ssh yourvideoagent-free --zone=us-central1-a
   ```

2. **Upload and run the setup script:**
   ```bash
   # Copy the setup script to the instance
   gcloud compute scp setup-app-on-instance.sh yourvideoagent-free:~ --zone=us-central1-a
   
   # SSH in and run it
   gcloud compute ssh yourvideoagent-free --zone=us-central1-a
   chmod +x setup-app-on-instance.sh
   ./setup-app-on-instance.sh
   ```

## Step 3: Configure Environment Variables

1. **Edit the environment file:**
   ```bash
   sudo nano /opt/yourvideoagent/.env
   ```

2. **Set your API keys:**
   ```env
   GEMINI_API_KEY=your_actual_gemini_api_key
   RECALL_AI_API_KEY=your_actual_recall_ai_key
   ENCRYPTION_KEY=your_32_character_encryption_key_here
   JWT_SECRET=your_jwt_secret_here
   ```

3. **Restart the backend:**
   ```bash
   sudo systemctl restart yourvideoagent-backend
   ```

## Step 4: Verify Deployment

1. **Check service status:**
   ```bash
   sudo systemctl status yourvideoagent-backend
   sudo systemctl status nginx
   ```

2. **Check logs:**
   ```bash
   sudo journalctl -u yourvideoagent-backend -f
   ```

3. **Test the application:**
   ```bash
   curl http://localhost:8080/health
   ```

## Step 5: Set Up Domain and SSL (Optional)

1. **Point your domain to the instance IP**

2. **Install SSL certificate:**
   ```bash
   sudo certbot --nginx -d your-domain.com
   ```

## Resource Monitoring

Monitor your f1-micro instance resources:

```bash
# Check memory usage
free -h

# Check disk usage
df -h

# Check running processes
htop

# Check service logs
sudo journalctl -u yourvideoagent-backend --since "1 hour ago"
```

## Always Free Tier Limits

- **Compute Engine:** 1 f1-micro instance per month
- **Storage:** 30GB HDD persistent disk
- **Network:** 1GB outbound data transfer per month (North America)
- **Cost:** $0/month (within limits)

## Troubleshooting

### Out of Memory Issues
If the instance runs out of memory (0.6GB is limited):

1. **Add swap space:**
   ```bash
   sudo fallocate -l 1G /swapfile
   sudo chmod 600 /swapfile
   sudo mkswap /swapfile
   sudo swapon /swapfile
   echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab
   ```

2. **Optimize applications:**
   - Reduce Node.js memory usage
   - Optimize Go application
   - Consider using external database for production

### Performance Optimization

1. **Enable gzip in nginx:**
   ```nginx
   gzip on;
   gzip_vary on;
   gzip_types text/plain text/css application/json application/javascript text/xml application/xml;
   ```

2. **Optimize PostgreSQL:**
   ```bash
   sudo nano /etc/postgresql/12/main/postgresql.conf
   # Set: shared_buffers = 128MB
   # Set: effective_cache_size = 256MB
   ```

## Backup Strategy

1. **Create instance snapshots:**
   ```bash
   gcloud compute disks snapshot yourvideoagent-free --zone=us-central1-a --snapshot-names=yourvideoagent-backup-$(date +%Y%m%d)
   ```

2. **Database backups:**
   ```bash
   sudo -u postgres pg_dump yourvideoagent > backup.sql
   ```

## Scaling Options

When you outgrow the free tier:
1. Upgrade to e2-micro or e2-small
2. Move database to Cloud SQL
3. Use Cloud Run for backend
4. Add Cloud CDN for frontend

## Support

- Check logs: `sudo journalctl -u yourvideoagent-backend -f`
- Monitor resources: `htop`
- Google Cloud console for instance metrics
- Always Free tier usage in billing console
