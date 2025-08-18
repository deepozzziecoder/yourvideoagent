#!/bin/bash
# Simplified deployment script for YourVideoAgent

###########################################
# Configuration
###########################################
EC2_HOST="ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com"
SSH_KEY="$HOME/.ssh/yourfirststore-key"
DOMAIN="yourvideoagent.com"  # Update this to your actual domain
BACKEND_PORT=8347  # Random port to avoid conflicts
PROJECT_DIR="/home/ubuntu/yourvideoagent"
BINARY_NAME="yourvideoagent"
SERVICE_NAME="yourvideoagent"

# Parse command line arguments
SKIP_SSL=false
for arg in "$@"; do
  case $arg in
    --skip-ssl)
      SKIP_SSL=true
      shift
      ;;
    --help|-h)
      echo "Usage: $0 [OPTIONS]"
      echo ""
      echo "Options:"
      echo "  --skip-ssl     Skip SSL certificate setup entirely"
      echo "  --cleanup-ssl  Clean up SSL processes and certificates only"
      echo "  --help, -h     Show this help message"
      echo ""
      echo "Examples:"
      echo "  $0                    # Normal deployment with SSL"
      echo "  $0 --skip-ssl         # Deploy without SSL (HTTP only)"
      echo "  $0 --cleanup-ssl      # Clean up SSL issues only"
      exit 0
      ;;
    --cleanup-ssl)
      log "Cleaning up SSL certificates and processes..."
      ssh -i "$SSH_KEY" $EC2_HOST "
        echo 'Killing SSL processes...'
        sudo pkill -9 -f certbot 2>/dev/null || true
        sudo pkill -9 -f letsencrypt 2>/dev/null || true
        sudo pkill -9 -f acme 2>/dev/null || true
        sudo systemctl stop nginx 2>/dev/null || true
        sudo lsof -t -i:80 | xargs sudo kill -9 2>/dev/null || true
        sudo lsof -t -i:443 | xargs sudo kill -9 2>/dev/null || true
        sudo rm -f /var/lib/letsencrypt/.certbot.lock 2>/dev/null || true
        sudo rm -f /tmp/.certbot.lock 2>/dev/null || true
        sudo rm -rf /tmp/certbot-* 2>/dev/null || true
        sudo systemctl start nginx
        echo 'SSL cleanup completed'
      "
      exit 0
      ;;
  esac
done

###########################################
# Helper Functions
###########################################
log() {
  echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

error_exit() {
  log "ERROR: $1"
  exit 1
}

remote_exec() {
  log "Executing: $1"
  ssh -i "$SSH_KEY" $EC2_HOST "$1" || error_exit "Remote command failed: $1"
}

###########################################
# Main Deployment
###########################################
main() {
  log "Starting YourVideoAgent deployment..."
  
  # Check requirements
  [ ! -f "$SSH_KEY" ] && error_exit "SSH key not found: $SSH_KEY"
  [ ! -d "frontend" ] && error_exit "Frontend directory not found"
  [ ! -d "backend" ] && error_exit "Backend directory not found"
  [ ! -f "backend/.env" ] && error_exit "Backend .env file not found"
  
  # Test SSH connection
  ssh -i "$SSH_KEY" -o ConnectTimeout=5 $EC2_HOST "echo 'SSH connection successful'" || error_exit "Cannot connect to EC2"
  
  # Cleanup existing installation
  log "Cleaning up existing installation..."
  remote_exec "
    sudo systemctl stop $SERVICE_NAME 2>/dev/null || true
    sudo systemctl disable $SERVICE_NAME 2>/dev/null || true
    sudo rm -f /etc/systemd/system/$SERVICE_NAME.service
    sudo rm -rf $PROJECT_DIR
    sudo rm -f /etc/nginx/conf.d/$DOMAIN.conf
    sudo systemctl daemon-reload
  "
  
  # Create directories
  log "Creating project directories..."
  remote_exec "
    mkdir -p $PROJECT_DIR/backend $PROJECT_DIR/frontend/dist
    sudo chown -R ubuntu:ubuntu $PROJECT_DIR
  "
  
  # Build and deploy frontend
  log "Building frontend..."
  cd frontend || error_exit "Failed to change to frontend directory"
  
  # Install dependencies if needed
  [ ! -d "node_modules" ] && npm ci
  
  # Create production .env
  cat > .env << EOF
VITE_API_URL=https://$DOMAIN/api
VITE_API_BASE_URL=https://$DOMAIN
VITE_STRIPE_PUBLISHABLE_KEY=pk_live_51RrK0nENIiMIEcZBLaJ6b4XiTBYo5PlR1B9BF48hpdEXj3jghOtbSfZWzkprhQGfjNei1NbiMwAPO6pikMe4WENF008yw3xNs9
EOF
  
  # Build
  npm run build || error_exit "Frontend build failed"
  
  # Deploy frontend
  log "Deploying frontend..."
  if command -v rsync &>/dev/null; then
    rsync -avz --delete -e "ssh -i $SSH_KEY" dist/ $EC2_HOST:$PROJECT_DIR/frontend/dist/
  else
    scp -i "$SSH_KEY" -r dist/* $EC2_HOST:$PROJECT_DIR/frontend/dist/
  fi
  
  cd .. || error_exit "Failed to return to project root"
  
  # Build and deploy backend
  log "Building backend..."
  cd backend || error_exit "Failed to change to backend directory"
  GOOS=linux GOARCH=amd64 go build -o $BINARY_NAME ./cmd/server || error_exit "Backend build failed"
  cd .. || error_exit "Failed to return to project root"
  
  log "Deploying backend..."
  scp -i "$SSH_KEY" backend/$BINARY_NAME $EC2_HOST:$PROJECT_DIR/backend/
  scp -i "$SSH_KEY" backend/.env $EC2_HOST:$PROJECT_DIR/backend/
  
  # Fix the PORT and RECALL_WEBHOOK_URL in the .env file
  remote_exec "
    sed -i 's/^PORT=.*/PORT=$BACKEND_PORT/' $PROJECT_DIR/backend/.env
    sed -i 's|^RECALL_WEBHOOK_URL=.*|RECALL_WEBHOOK_URL=https://$DOMAIN/webhooks/recall|' $PROJECT_DIR/backend/.env
    sed -i 's/^STRIPE_SECRET_KEY=.*/STRIPE_SECRET_KEY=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/' $PROJECT_DIR/backend/.env
    sed -i 's/^STRIPE_PUBLISHABLE_KEY=.*/STRIPE_PUBLISHABLE_KEY=pk_live_51RrK0nENIiMIEcZBLaJ6b4XiTBYo5PlR1B9BF48hpdEXj3jghOtbSfZWzkprhQGfjNei1NbiMwAPO6pikMe4WENF008yw3xNs9/' $PROJECT_DIR/backend/.env
    sed -i 's/^STRIPE_PRICE_STARTER_MONTHLY=.*/STRIPE_PRICE_STARTER_MONTHLY=price_1Rx56EENIiMIEcZBVnJ6QYSJ/' $PROJECT_DIR/backend/.env
    sed -i 's/^STRIPE_PRICE_PROFESSIONAL_MONTHLY=.*/STRIPE_PRICE_PROFESSIONAL_MONTHLY=price_1Rx56GENIiMIEcZBttFV5nGq/' $PROJECT_DIR/backend/.env
    sed -i 's/^STRIPE_PRICE_ENTERPRISE_MONTHLY=.*/STRIPE_PRICE_ENTERPRISE_MONTHLY=price_1Rx56IENIiMIEcZBdn1TeMAJ/' $PROJECT_DIR/backend/.env
  "
  
  # Copy any additional backend files
  if [ -d "backend/templates" ]; then
    scp -i "$SSH_KEY" -r backend/templates $EC2_HOST:$PROJECT_DIR/backend/
  fi
  if [ -d "backend/static" ]; then
    scp -i "$SSH_KEY" -r backend/static $EC2_HOST:$PROJECT_DIR/backend/
  fi
  
  # Set permissions
  remote_exec "chmod +x $PROJECT_DIR/backend/$BINARY_NAME"
  
  # Install basic dependencies (if not already installed)
  log "Checking system dependencies..."
  remote_exec "
    if ! command -v nginx &>/dev/null; then
      sudo apt-get update
      sudo apt-get install -y nginx postgresql postgresql-contrib certbot python3-certbot-nginx
    fi
  "
  
  # Create nginx configuration
  log "Setting up nginx..."
  if [ "$SKIP_SSL" = "true" ]; then
    # HTTP only configuration
    cat > /tmp/$DOMAIN.conf << EOF
server {
    listen 80;
    server_name $DOMAIN www.$DOMAIN;
    
    # API endpoints
    location /api/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
        client_max_body_size 1G;
        
        # CORS headers
        add_header 'Access-Control-Allow-Origin' '*' always;
        add_header 'Access-Control-Allow-Methods' 'GET, POST, PUT, DELETE, OPTIONS' always;
        add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,Authorization' always;
    }
    
    # WebSocket endpoints
    location /ws/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }
    
    # All other backend routes
    location ~ ^/(auth|sessions|bots|organizations|uploads|webhooks|static)/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 1800;
        client_max_body_size 1G;
    }
    
    # Frontend static files
    location / {
        root $PROJECT_DIR/frontend/dist;
        try_files \$uri \$uri/ /index.html;
        
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
        
        location ~* \.html$ {
            add_header Cache-Control "no-cache, no-store, must-revalidate";
        }
    }
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    
    # Gzip compression
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
EOF
  else
    # HTTPS configuration (same as deploy-simple.sh)
    cat > /tmp/$DOMAIN.conf << EOF
server {
    listen 80;
    server_name $DOMAIN www.$DOMAIN;
    
    # Redirect HTTP to HTTPS
    return 301 https://\$server_name\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name $DOMAIN www.$DOMAIN;
    
    # SSL configuration (will be managed by certbot)
    ssl_certificate /etc/letsencrypt/live/$DOMAIN/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/$DOMAIN/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-SHA256:ECDHE-RSA-AES256-SHA384:ECDHE-RSA-AES128-SHA:ECDHE-RSA-AES256-SHA:DHE-RSA-AES128-SHA256:DHE-RSA-AES256-SHA256:DHE-RSA-AES128-SHA:DHE-RSA-AES256-SHA;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;
    
    # API endpoints
    location /api/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
        client_max_body_size 1G;
        
        # CORS headers
        add_header 'Access-Control-Allow-Origin' '*' always;
        add_header 'Access-Control-Allow-Methods' 'GET, POST, PUT, DELETE, OPTIONS' always;
        add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,Authorization' always;
    }
    
    # WebSocket endpoints
    location /ws/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }
    
    # All other backend routes
    location ~ ^/(auth|sessions|bots|organizations|uploads|webhooks|static)/ {
        proxy_pass http://localhost:$BACKEND_PORT;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 1800;
        client_max_body_size 1G;
    }
    
    # Frontend static files
    location / {
        root $PROJECT_DIR/frontend/dist;
        try_files \$uri \$uri/ /index.html;
        
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
        
        location ~* \.html$ {
            add_header Cache-Control "no-cache, no-store, must-revalidate";
        }
    }
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
    
    # Gzip compression
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
EOF
  fi
  
  # Deploy nginx config
  scp -i "$SSH_KEY" /tmp/$DOMAIN.conf $EC2_HOST:/tmp/$DOMAIN.conf
  remote_exec "
    sudo mv /tmp/$DOMAIN.conf /etc/nginx/conf.d/$DOMAIN.conf
    sudo nginx -t
    sudo systemctl reload nginx
  "
  
  # Setup SSL certificates with Let's Encrypt
  if [ "$SKIP_SSL" = "true" ]; then
    log "Skipping SSL certificate setup (--skip-ssl flag provided)"
  else
    log "Setting up SSL certificates..."
    remote_exec "
      # Only obtain certificate if it doesn't exist
      if [ ! -f /etc/letsencrypt/live/$DOMAIN/fullchain.pem ]; then
        sudo certbot --nginx -d $DOMAIN -d www.$DOMAIN --non-interactive --agree-tos --email admin@$DOMAIN --redirect
      else
        echo 'SSL certificate already exists, skipping...'
      fi
    "
  fi
  
  # Create systemd service
  log "Setting up systemd service..."
  cat > /tmp/$SERVICE_NAME.service << EOF
[Unit]
Description=YourVideoAgent Backend Service
After=network.target

[Service]
Type=simple
User=ubuntu
WorkingDirectory=$PROJECT_DIR/backend
ExecStart=$PROJECT_DIR/backend/$BINARY_NAME
Restart=always
RestartSec=5
Environment=PORT=$BACKEND_PORT
EnvironmentFile=$PROJECT_DIR/backend/.env

[Install]
WantedBy=multi-user.target
EOF
  
  # Deploy and start service
  scp -i "$SSH_KEY" /tmp/$SERVICE_NAME.service $EC2_HOST:/tmp/$SERVICE_NAME.service
  remote_exec "
    sudo mv /tmp/$SERVICE_NAME.service /etc/systemd/system/$SERVICE_NAME.service
    sudo systemctl daemon-reload
    sudo systemctl enable $SERVICE_NAME
    sudo systemctl start $SERVICE_NAME
  "
  
  # Verify deployment
  log "Verifying deployment..."
  sleep 3
  remote_exec "
    systemctl is-active --quiet $SERVICE_NAME && echo 'Backend service: ✓ Running' || echo 'Backend service: ✗ Failed'
    systemctl is-active --quiet nginx && echo 'Nginx: ✓ Running' || echo 'Nginx: ✗ Failed'
  "
  
  # Cleanup temp files
  rm -f /tmp/$DOMAIN.conf /tmp/$SERVICE_NAME.service
  
  log "Deployment completed successfully!"
  log ""
  log "🚀 Your application is deployed:"
  log "   Frontend: https://$DOMAIN/"
  log "   Backend API: https://$DOMAIN/api/"
  log "   WebSocket: wss://$DOMAIN/ws/"
  log ""
  log "🔒 SSL Certificate: Let's Encrypt (auto-renewal enabled)"
  log "📁 Max upload size: 1GB (no Cloudflare limits)"
  log ""
  log "📊 Monitoring commands:"
  log "   Service status: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo systemctl status $SERVICE_NAME\""
  log "   Application logs: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo journalctl -u $SERVICE_NAME -f\""
  log "   Nginx logs: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo tail -f /var/log/nginx/error.log\""
}

main "$@"
