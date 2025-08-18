#!/bin/bash
# Deployment script for YourVideoAgent to EC2 instance with checksum-based file syncing

###########################################
# Configuration Section
###########################################
EC2_HOST="ubuntu@ec2-54-79-188-115.ap-southeast-2.compute.amazonaws.com"
SSH_KEY="$HOME/.ssh/yourfirststore-key"
DOMAIN="yourvideoagent.com"  # Update this to your actual domain
BACKEND_PORT=8347  # Random port to avoid conflicts
PROJECT_DIR="/home/ubuntu/yourvideoagent"
LOG_FILE="deployment_$(date +%Y%m%d_%H%M%S).log"
NODE_VERSION="18.x"
CHECKSUM_DIR=".deploy_checksums"  # Directory to store local checksums
FORCE_SYNC=true  # Force sync regardless of checksums
BACKEND_BINARY_NAME="yourvideoagent"  # Updated binary name
SERVICE_NAME="yourvideoagent"  # Updated service name

###########################################
# Helper Functions
###########################################

log() {
  local message="$1"
  local timestamp
  timestamp=$(date "+%Y-%m-%d %H:%M:%S")
  echo "[$timestamp] $message" | tee -a "$LOG_FILE"
}

error_exit() {
  local message="$1"
  log "ERROR: $message"
  exit 1
}

remote_exec() {
  log "Executing on EC2: $1"
  ssh -i "$SSH_KEY" $EC2_HOST "$1" || error_exit "Remote command failed: $1"
}

# Cleanup existing YourVideoAgent installations only
cleanup_existing_installation() {
  log "Cleaning up existing YourVideoAgent installations..."
  
  # Stop and disable existing yourvideoagent service only
  log "Stopping existing YourVideoAgent services..."
  ssh -i "$SSH_KEY" $EC2_HOST "
    sudo systemctl stop yourvideoagent.service 2>/dev/null || true
    sudo systemctl disable yourvideoagent.service 2>/dev/null || true
  " || log "Warning: YourVideoAgent service might not have been stopped"
  
  # Remove yourvideoagent service files only
  log "Removing YourVideoAgent service files..."
  ssh -i "$SSH_KEY" $EC2_HOST "
    sudo rm -f /etc/systemd/system/yourvideoagent.service
    sudo systemctl daemon-reload
  " || log "Warning: YourVideoAgent service files might not have been removed"
  
  # Kill any running yourvideoagent processes only
  log "Killing running YourVideoAgent processes..."
  ssh -i "$SSH_KEY" $EC2_HOST "
    sudo pkill -f 'yourvideoagent' || true
  " || log "Warning: Some YourVideoAgent processes might still be running"
  
  # Remove only yourvideoagent project directory
  log "Removing YourVideoAgent project directory..."
  ssh -i "$SSH_KEY" $EC2_HOST "
    sudo rm -rf $PROJECT_DIR
  " || log "Warning: YourVideoAgent directory might not have been removed"
  
  # Remove only old nginx configurations (keep current conf.d setup)
  log "Removing old YourVideoAgent nginx configurations..."
  ssh -i "$SSH_KEY" $EC2_HOST "
    sudo rm -f /etc/nginx/sites-enabled/yourvideoagent.com.conf
    sudo rm -f /etc/nginx/sites-enabled/$DOMAIN.conf
    sudo rm -f /etc/nginx/sites-available/yourvideoagent.com.conf
    sudo rm -f /etc/nginx/sites-available/$DOMAIN.conf
    sudo rm -f /etc/nginx/conf.d/yourvideoagent.conf
    # Keep the current domain conf in conf.d - don't remove /etc/nginx/conf.d/$DOMAIN.conf
    sudo nginx -t && sudo systemctl reload nginx || echo 'Nginx reload failed, continuing...'
  " || log "Warning: Some old YourVideoAgent nginx configurations might not have been removed"
  
  # Note: SSL certificates are managed by Cloudflare, no local cleanup needed
  log "SSL certificates are managed by Cloudflare - skipping certificate cleanup"
  
  log "YourVideoAgent cleanup completed"
}

# Initialize checksum directory structure
init_checksum_dir() {
  log "Setting up checksum tracking directories..."
  mkdir -p "$CHECKSUM_DIR/frontend" "$CHECKSUM_DIR/backend"
  # Create empty checksum files if they don't exist
  touch "$CHECKSUM_DIR/frontend/current.md5" "$CHECKSUM_DIR/frontend/remote.md5"
  touch "$CHECKSUM_DIR/backend/current.md5" "$CHECKSUM_DIR/backend/remote.md5"
  remote_exec "mkdir -p $PROJECT_DIR/.checksums/frontend $PROJECT_DIR/.checksums/backend"
}

# Calculate checksums for a directory
calculate_checksums() {
  local dir="$1"
  local output_file="$2"
  log "Calculating checksums for $dir..."
  
  # Ensure output directory exists
  mkdir -p "$(dirname "$output_file")"
  
  if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS uses md5 instead of md5sum
    find "$dir" -type f -not -path "*/node_modules/*" -not -path "*/\.*/*" -exec md5 -q {} \; | sort > "$output_file"
  else
    # Linux and others use md5sum
    find "$dir" -type f -not -path "*/node_modules/*" -not -path "*/\.*/*" -exec md5sum {} \; | sort > "$output_file"
  fi
}

# Get remote checksums
get_remote_checksums() {
  local remote_dir="$1"
  local output_file="$2"
  log "Retrieving remote checksums for $remote_dir..."
  
  # Create a temporary file for remote checksums
  remote_exec "
    if command -v md5sum &>/dev/null; then
      find $remote_dir -type f -not -path '*/\.*/*' -exec md5sum {} \; | sort > $PROJECT_DIR/.checksums/temp.md5
    else
      # macOS or BSD systems might use md5 instead
      find $remote_dir -type f -not -path '*/\.*/*' -exec md5 -q {} \; | sort > $PROJECT_DIR/.checksums/temp.md5
    fi
  "
  # Download the remote checksum file
  scp -i "$SSH_KEY" "$EC2_HOST:$PROJECT_DIR/.checksums/temp.md5" "$output_file" 2>/dev/null || echo "No remote checksums found"
}

# Compare checksums to determine if sync is needed
needs_sync() {
  local local_checksums="$1"
  local remote_checksums="$2"
  
  # If FORCE_SYNC is true, always sync
  if [ "$FORCE_SYNC" = true ]; then
    log "Force sync enabled, syncing regardless of checksums"
    return 0  # Return "true", sync needed
  fi
  
  if [ ! -f "$remote_checksums" ]; then
    log "No remote checksums found, sync required"
    return 0  # Return "true", sync needed
  fi
  
  if ! cmp -s "$local_checksums" "$remote_checksums"; then
    log "Checksums differ, sync required"
    return 0  # Return "true", sync needed
  else
    log "Checksums match, no sync needed"
    return 1  # Return "false", no sync needed
  fi
}

# Sync files based on checksum comparison
sync_files() {
  local src_dir="$1"
  local dest_dir="$2"
  local local_checksums="$3"
  local remote_checksums="$4"
  local remote_checksum_dir="$5"
  
  if needs_sync "$local_checksums" "$remote_checksums"; then
    log "Syncing $src_dir to $dest_dir..."
    
    # Use rsync for efficient transfer (install via brew install rsync if needed on macOS)
    if command -v rsync &>/dev/null; then
      rsync -avz --delete -e "ssh -i $SSH_KEY" "$src_dir/" "$EC2_HOST:$dest_dir/" \
        --exclude "node_modules" --exclude ".git" || error_exit "Failed to sync $src_dir to $dest_dir"
    else
      # Fallback to scp if rsync is not available
      log "Warning: rsync not found, falling back to scp (less efficient)"
      scp -i "$SSH_KEY" -r "$src_dir"/* "$EC2_HOST:$dest_dir/" || error_exit "Failed to copy $src_dir to $dest_dir"
    fi
    
    # Update remote checksums
    scp -i "$SSH_KEY" "$local_checksums" "$EC2_HOST:$remote_checksum_dir/current.md5" || log "Warning: Failed to update remote checksums"
    
    return 0  # Changes were synced
  else
    log "No changes detected in $src_dir, skipping sync"
    return 1  # No changes were synced
  fi
}

check_requirements() {
  log "Checking local requirements..."
  
  # Check if SSH key file exists and has correct permissions
  if [ ! -f "$SSH_KEY" ]; then
    error_exit "SSH key file not found: $SSH_KEY"
  fi
  
  # Fix permissions if needed
  current_perms=$(stat -f "%OLp" "$SSH_KEY")
  if [ "$current_perms" != "600" ]; then
    log "Fixing SSH key file permissions from $current_perms to 600"
    chmod 600 "$SSH_KEY" || error_exit "Failed to set permissions on SSH key file"
  fi
  
  # Test SSH connection
  log "Testing SSH connection..."
  ssh -i "$SSH_KEY" -o ConnectTimeout=5 $EC2_HOST "echo Connection successful" || error_exit "Cannot connect to EC2 instance"
  
  # Check if frontend and backend directories exist locally
  if [ ! -d "frontend" ] || [ ! -d "backend" ]; then
    error_exit "Frontend or backend directory not found in current directory"
  fi
  
  # Check if backend .env file exists
  if [ ! -f "backend/.env" ]; then
    error_exit "Missing .env file in backend directory"
  fi
  
  # Check for rsync (recommended for efficient transfers)
  if ! command -v rsync &>/dev/null; then
    log "Warning: rsync not found. For more efficient transfers, install rsync (brew install rsync on macOS)"
  fi
  
  log "All requirements satisfied"
}

###########################################
# Main Deployment Steps
###########################################

main() {
  log "Starting YourVideoAgent deployment to $EC2_HOST for domain $DOMAIN..."
  log "FORCE_SYNC is set to: $FORCE_SYNC (true = always sync files regardless of checksums)"
  
  # Check requirements before proceeding
  check_requirements
  
  # Cleanup existing installations
  cleanup_existing_installation
  
  # Initialize checksum directories
  init_checksum_dir
  
  # 1. Create project directory structure on remote server with correct permissions
  log "Creating directory structure with proper permissions..."
  remote_exec "
    # Create directories (only what's needed for production)
    mkdir -p $PROJECT_DIR/backend $PROJECT_DIR/frontend/dist

    # Add Ubuntu user to www-data group if not already
    sudo usermod -a -G www-data ubuntu
    
    # Change ownership of project directory to ubuntu user
    sudo chown -R ubuntu:ubuntu $PROJECT_DIR

    # Set proper permissions for directories
    chmod 755 $PROJECT_DIR
    chmod 755 $PROJECT_DIR/backend
    chmod 755 $PROJECT_DIR/frontend
    chmod 755 $PROJECT_DIR/frontend/dist
    
    # Remove any development files that shouldn't be in production
    sudo rm -f $PROJECT_DIR/frontend/vite.config.ts
    sudo rm -f $PROJECT_DIR/frontend/package.json
    sudo rm -f $PROJECT_DIR/frontend/tsconfig*.json
    sudo rm -rf $PROJECT_DIR/frontend/src
    sudo rm -rf $PROJECT_DIR/frontend/node_modules
  "
  
  # 2. Install dependencies on remote server if not already installed
  log "Checking if dependencies are already installed..."
  if ! remote_exec "command -v nginx &> /dev/null" &> /dev/null; then
    log "Installing dependencies on EC2..."
    remote_exec "
      sudo apt-get update && 
      sudo apt-get install -y nginx postgresql postgresql-contrib curl git && 
      curl -fsSL https://deb.nodesource.com/setup_${NODE_VERSION} | sudo -E bash - && 
      sudo apt-get install -y nodejs
    "
  else
    log "Dependencies already installed, skipping installation"
  fi

  # 2b. Install Chrome, ChromeDriver, and Xvfb for video processing environment
  log "Checking if Google Chrome is installed for video processing environment..."
  if ! remote_exec "command -v google-chrome &> /dev/null"; then
    log "Google Chrome not found. Installing Chrome, ChromeDriver, Xvfb, and related dependencies..."
    remote_exec "
      set -e # Exit immediately if a command exits with a non-zero status.
      echo 'Starting installation of Chrome, ChromeDriver, and Xvfb...'
      sudo apt-get update -y

      echo 'Installing prerequisites for Chrome and ChromeDriver...'
      # Added curl here as it's used later and might not be in the minimal base image
      sudo apt-get install -y wget unzip fontconfig libfontconfig1 libnss3 libxss1 libappindicator1 libindicator7 libgbm-dev libasound2 curl

      echo 'Installing Google Chrome Stable...'
      wget -q https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb -P /tmp/
      sudo apt-get install -y /tmp/google-chrome-stable_current_amd64.deb
      rm /tmp/google-chrome-stable_current_amd64.deb
      INSTALLED_CHROME_VERSION=\\\$(google-chrome --version)
      echo \\\"Installed Google Chrome version: \\\$INSTALLED_CHROME_VERSION\\\"

      echo 'Installing ChromeDriver...'
      CHROME_VERSION_FULL=\\\$(google-chrome --product-version)
      if [ -z \\\"\\\$CHROME_VERSION_FULL\\\" ]; then
        echo 'ERROR: Failed to get installed Chrome version.' >&2; exit 1;
      fi
      echo \\\"Full Chrome version for ChromeDriver matching: \\\$CHROME_VERSION_FULL\\\"

      # Try to get ChromeDriver version for the full Chrome version
      CHROMEDRIVER_VERSION=\\\$(curl -s \\\"https://googlechromelabs.github.io/chrome-for-testing/LATEST_RELEASE_\\\${CHROME_VERSION_FULL}\\\")

      # If not found for full version, try with major version
      if [ -z \\\"\\\$CHROMEDRIVER_VERSION\\\" ]; then
        echo \\\"ChromeDriver version not found for full Chrome version \\\$CHROME_VERSION_FULL. Trying major version.\\\"
        CHROME_MAJOR_VERSION=\\\$(echo \\\$CHROME_VERSION_FULL | cut -d. -f1)
        CHROMEDRIVER_VERSION=\\\$(curl -s \\\"https://googlechromelabs.github.io/chrome-for-testing/LATEST_RELEASE_\\\${CHROME_MAJOR_VERSION}\\\")
      fi

      if [ -z \\\"\\\$CHROMEDRIVER_VERSION\\\" ]; then
        echo \\\"ERROR: Failed to determine ChromeDriver version for Chrome \\\$CHROME_VERSION_FULL.\\\" >&2; exit 1;
      fi
      echo \\\"Determined ChromeDriver version to download: \\\$CHROMEDRIVER_VERSION\\\"

      CHROMEDRIVER_ZIP=\\\"chromedriver-linux64.zip\\\"
      # Try new primary URL, then fallback
      wget -q \\\"https://edgedl.me.gvt1.com/edgedl/chrome/chrome-for-testing/\\\${CHROMEDRIVER_VERSION}/linux64/\${CHROMEDRIVER_ZIP}\\\" -P /tmp/ || \\
      wget -q \\\"https://storage.googleapis.com/chrome-for-testing-public/\\\${CHROMEDRIVER_VERSION}/linux64/\${CHROMEDRIVER_ZIP}\\\" -P /tmp/

      if [ ! -f \\\"/tmp/\${CHROMEDRIVER_ZIP}\\\" ]; then
        echo \\\"ERROR: Failed to download ChromeDriver version \\\$CHROMEDRIVER_VERSION.\\\" >&2; exit 1;
      fi

      unzip -o /tmp/\${CHROMEDRIVER_ZIP} -d /tmp/
      if [ -f \\\"/tmp/chromedriver-linux64/chromedriver\\\" ]; then
        sudo mv /tmp/chromedriver-linux64/chromedriver /usr/local/bin/chromedriver
      elif [ -f \\\"/tmp/chromedriver\\\" ]; then # Fallback if unzipped directly
        sudo mv /tmp/chromedriver /usr/local/bin/chromedriver
      else
        echo 'ERROR: ChromeDriver executable not found in /tmp/chromedriver-linux64/ or /tmp/ after unzipping.' >&2; exit 1;
      fi
      
      sudo chmod +x /usr/local/bin/chromedriver
      rm /tmp/\${CHROMEDRIVER_ZIP}
      rm -rf /tmp/chromedriver-linux64 # Clean up the unzipped directory if it exists

      INSTALLED_CHROMEDRIVER_VERSION=\\\$(chromedriver --version || echo \\\"Failed to get ChromeDriver version\\\")
      echo \\\"Installed ChromeDriver version: \\\$INSTALLED_CHROMEDRIVER_VERSION\\\"

      echo 'Installing Xvfb (X Virtual Framebuffer)...'
      sudo apt-get install -y xvfb
      echo 'Installed Xvfb.'

      echo 'Installing additional headless Chrome dependencies...'
      # Some might be redundant but ensures all common ones are covered
      sudo apt-get install -y libglib2.0-0 libdbus-1-3 libatk1.0-0 libatk-bridge2.0-0 libcups2 libdrm2 libgbm1 libx11-6 libxcomposite1 libxdamage1 libxext6 libxfixes3 libxrandr2 libxtst6 fonts-liberation lsb-release xdg-utils
      echo 'Installed additional headless Chrome dependencies.'
      echo 'Chrome, ChromeDriver, and Xvfb installation process finished.'
    "
  else
    log "Google Chrome is already installed. Will not attempt reinstallation."
    remote_exec '
      CHROME_VERSION_OUTPUT=$(google-chrome --version 2>/dev/null || echo "Chrome: Not found or error")
      echo "Current Google Chrome version: $CHROME_VERSION_OUTPUT"
      CHROMEDRIVER_VERSION_OUTPUT=$(chromedriver --version 2>/dev/null || echo "ChromeDriver: Not found or error")
      echo "Current ChromeDriver version: $CHROMEDRIVER_VERSION_OUTPUT"
    '
  fi
  
  # 3. Build frontend with production environment
  log "Building frontend with production environment..."
  cd frontend || error_exit "Failed to change to frontend directory"
  
  # Check if node_modules exists
  if [ ! -d "node_modules" ]; then
    log "Installing frontend dependencies..."
    npm ci || error_exit "Failed to install frontend dependencies"
  fi
  
  # Create production .env file for build
  log "Creating production environment file..."
  cat > .env << EOF
VITE_API_BASE_URL=https://$DOMAIN
EOF
  
  # Build frontend
  log "Building frontend..."
  npm run build || error_exit "Failed to build frontend"
  
  # Calculate local checksums for frontend (only dist directory)
  calculate_checksums "dist" "../$CHECKSUM_DIR/frontend/current.md5"
  
  # Get remote checksums for frontend
  get_remote_checksums "$PROJECT_DIR/frontend/dist" "../$CHECKSUM_DIR/frontend/remote.md5"
  
  # Sync frontend files if needed (only built static files)
  sync_files "dist" "$PROJECT_DIR/frontend/dist" "../$CHECKSUM_DIR/frontend/current.md5" "../$CHECKSUM_DIR/frontend/remote.md5" "$PROJECT_DIR/.checksums/frontend"
  
  # Copy only the production .env file (vite.config.ts stays local for development)
  scp -i "$SSH_KEY" .env $EC2_HOST:$PROJECT_DIR/frontend/ || error_exit "Failed to copy frontend .env"
  
  # 4. Build backend locally
  log "Building backend locally..."
  cd .. || error_exit "Failed to change to project root directory"
  
  # Build for Linux (EC2 target)
  log "Cross-compiling backend for Linux..."
  GOOS=linux GOARCH=amd64 go build -o backend/$BACKEND_BINARY_NAME ./backend || error_exit "Failed to build backend locally"
  
  # Calculate local checksums for backend binary and config files
  log "Calculating checksums for backend files..."
  # Create a temporary directory for checksum calculation
  mkdir -p /tmp/backend_deploy
  cp backend/$BACKEND_BINARY_NAME /tmp/backend_deploy/
  cp backend/.env /tmp/backend_deploy/
  # Include any other necessary backend files
  if [ -d "backend/static" ]; then
    cp -r backend/static /tmp/backend_deploy/
  fi
  if [ -d "backend/templates" ]; then
    cp -r backend/templates /tmp/backend_deploy/
  fi
  
  calculate_checksums "/tmp/backend_deploy" "$CHECKSUM_DIR/backend/current.md5"
  
  # Get remote checksums for backend
  get_remote_checksums "$PROJECT_DIR/backend" "$CHECKSUM_DIR/backend/remote.md5"
  
  # 5. Copy backend files to EC2
  if needs_sync "$CHECKSUM_DIR/backend/current.md5" "$CHECKSUM_DIR/backend/remote.md5"; then
    log "Syncing backend files to EC2..."
    
    # Create the backend directory
    remote_exec "mkdir -p $PROJECT_DIR/backend"
    
    # Copy binary
    scp -i "$SSH_KEY" backend/$BACKEND_BINARY_NAME $EC2_HOST:$PROJECT_DIR/backend/ || error_exit "Failed to copy backend binary"
    
    # Copy .env file
    scp -i "$SSH_KEY" backend/.env $EC2_HOST:$PROJECT_DIR/backend/ || error_exit "Failed to copy backend .env"
    
    # Copy static files if they exist
    if [ -d "backend/static" ]; then
      log "Copying static files..."
      if command -v rsync &>/dev/null; then
        rsync -avz -e "ssh -i $SSH_KEY" backend/static/ "$EC2_HOST:$PROJECT_DIR/backend/static/" || error_exit "Failed to sync static files"
      else
        scp -i "$SSH_KEY" -r backend/static $EC2_HOST:$PROJECT_DIR/backend/ || error_exit "Failed to copy static files"
      fi
    fi
    
    # Copy template files if they exist
    if [ -d "backend/templates" ]; then
      log "Copying template files..."
      if command -v rsync &>/dev/null; then
        rsync -avz -e "ssh -i $SSH_KEY" backend/templates/ "$EC2_HOST:$PROJECT_DIR/backend/templates/" || error_exit "Failed to sync template files"
      else
        scp -i "$SSH_KEY" -r backend/templates $EC2_HOST:$PROJECT_DIR/backend/ || error_exit "Failed to copy template files"
      fi
    fi
    
    # Update remote checksums
    scp -i "$SSH_KEY" "$CHECKSUM_DIR/backend/current.md5" "$EC2_HOST:$PROJECT_DIR/.checksums/backend/current.md5" || log "Warning: Failed to update remote checksums"
    
    log "Backend files synced successfully"
  else
    log "No changes detected in backend, skipping sync"
  fi
  
  # Clean up temporary directory
  rm -rf /tmp/backend_deploy
  
  # 6. Set permissions for web server access
  log "Setting correct permissions for application files..."
  remote_exec "
    # Change ownership to www-data for frontend
    sudo chown -R www-data:www-data $PROJECT_DIR/frontend

    # Make directories group-writable
    sudo find $PROJECT_DIR/frontend -type d -exec chmod 775 {} \;

    # Make files group-readable/writable
    sudo find $PROJECT_DIR/frontend -type f -exec chmod 664 {} \;

    # Ensure any scripts are executable
    sudo find $PROJECT_DIR/frontend -name '*.sh' -exec chmod +x {} \;
    
    # Set proper backend permissions
    sudo chown -R ubuntu:ubuntu $PROJECT_DIR/backend
    chmod 750 $PROJECT_DIR/backend/$BACKEND_BINARY_NAME
  "
  
  # 7. Optimize Nginx configuration for better performance
  log "Optimizing Nginx configuration..."
  remote_exec "
    # Increase server names hash bucket size to avoid warnings
    if ! grep -q 'server_names_hash_bucket_size' /etc/nginx/nginx.conf; then
      sudo sed -i '/http {/a\\        server_names_hash_bucket_size 128;' /etc/nginx/nginx.conf
    fi
    
    # Remove any conflicting default site and old site configs (but preserve conf.d configs)
    sudo rm -f /etc/nginx/sites-enabled/default
    sudo rm -f /etc/nginx/sites-enabled/cvseeyou*
    sudo rm -f /etc/nginx/sites-available/cvseeyou*
    
    # Test nginx config
    sudo nginx -t
  "
  
  # 8. Setup Nginx configuration
  log "Configuring Nginx for YourVideoAgent..."
  
  # Create nginx config file for conf.d directory
  cat > /tmp/${DOMAIN}.conf << EOF
server {
    listen 80;
    server_name ${DOMAIN} www.${DOMAIN};
    
    # API endpoints for YourVideoAgent
    location /api/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_cache_bypass \$http_upgrade;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        
        # Add timeout settings
        proxy_read_timeout 300;
        proxy_connect_timeout 300;
        proxy_send_timeout 300;
        
        # Enable CORS headers
        add_header 'Access-Control-Allow-Origin' '*' always;
        add_header 'Access-Control-Allow-Methods' 'GET, POST, PUT, DELETE, OPTIONS' always;
        add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,Authorization' always;
        
        # Handle preflight requests
        if (\$request_method = 'OPTIONS') {
            add_header 'Access-Control-Allow-Origin' '*';
            add_header 'Access-Control-Allow-Methods' 'GET, POST, PUT, DELETE, OPTIONS';
            add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,Authorization';
            add_header 'Access-Control-Max-Age' 1728000;
            add_header 'Content-Type' 'text/plain; charset=utf-8';
            add_header 'Content-Length' 0;
            return 204;
        }
    }

    # Webhook endpoints for video processing callbacks
    location /webhooks/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
        client_max_body_size 100M;  # Larger for video uploads
    }

    # WebSocket endpoints for real-time video session features
    location /ws/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_cache_bypass \$http_upgrade;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        
        # WebSocket specific settings
        proxy_read_timeout 86400;  # 24 hours for long-lived connections
        proxy_send_timeout 86400;  # 24 hours for long-lived connections
        proxy_connect_timeout 60;  # 1 minute connection timeout
        
        # Enable CORS for WebSocket connections
        add_header 'Access-Control-Allow-Origin' '*' always;
        add_header 'Access-Control-Allow-Methods' 'GET, POST, OPTIONS' always;
        add_header 'Access-Control-Allow-Headers' 'DNT,User-Agent,X-Requested-With,If-Modified-Since,Cache-Control,Content-Type,Range,Authorization,Upgrade,Connection' always;
    }
        location /sitemap.xml {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
        client_max_body_size 10M;
    }

    # Upload endpoint
    location /upload/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
        client_max_body_size 10M;
    }

    # Compare endpoint
    location /compare {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }

    # Auth endpoint proxy
    location /auth/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }

    # Recruiter endpoint proxy
    location /recruiter/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }

    # Candidates endpoint proxy
    location /candidates/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }
        # Candidates endpoint proxy
    location /blogs {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }

    # Static files for video assets
    location /static/ {
        proxy_pass http://localhost:${BACKEND_PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 300;
    }

    # Frontend static files
    location / {
        root ${PROJECT_DIR}/frontend/dist;
        try_files \$uri \$uri/ /index.html;
        
        # Cache control headers for SPA
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
        
        # No cache for HTML files
        location ~* \.html$ {
            add_header Cache-Control 'no-store, no-cache, must-revalidate, proxy-revalidate';
            expires off;
        }
        
        # Security headers
        add_header X-Frame-Options "SAMEORIGIN" always;
        add_header X-Content-Type-Options "nosniff" always;
        add_header X-XSS-Protection "1; mode=block" always;
        add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    }
    
    # Gzip compression
    gzip on;
    gzip_vary on;
    gzip_min_length 1000;
    gzip_proxied expired no-cache no-store private auth;
    gzip_types text/plain text/css text/xml text/javascript application/javascript application/x-javascript application/xml application/json;
    gzip_disable "MSIE [1-6]\.";
}
EOF

  # Copy nginx config to server and enable it
  scp -i "$SSH_KEY" /tmp/${DOMAIN}.conf $EC2_HOST:/tmp/${DOMAIN}.conf || error_exit "Failed to copy nginx config to EC2"
  
  # Move the config file to conf.d directory (prioritized over sites-enabled)
  remote_exec "
    sudo mv /tmp/${DOMAIN}.conf /etc/nginx/conf.d/${DOMAIN}.conf &&
    sudo nginx -t || { echo 'Nginx config test failed'; exit 1; } &&
    sudo systemctl reload nginx
  "
  
  # Note: SSL certificates are managed by Cloudflare, skipping SSL setup
  log "SSL certificates are managed by Cloudflare - no SSL setup needed"
  
  # 9. Create systemd service for backend
  log "Setting up systemd service for backend..."
  
  # Create service file
  cat > /tmp/${SERVICE_NAME}.service << EOF
[Unit]
Description=YourVideoAgent Backend Service
After=network.target postgresql.service

[Service]
Type=simple
User=ubuntu
WorkingDirectory=${PROJECT_DIR}/backend
ExecStart=${PROJECT_DIR}/backend/${BACKEND_BINARY_NAME}
Restart=always
RestartSec=5
Environment=PORT=${BACKEND_PORT}
# Load all environment variables
EnvironmentFile=${PROJECT_DIR}/backend/.env
# Set resource limits
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

  # Copy service file to EC2
  scp -i "$SSH_KEY" /tmp/${SERVICE_NAME}.service $EC2_HOST:/tmp/${SERVICE_NAME}.service || error_exit "Failed to copy service file to EC2"
  
  # Install and enable the service
  remote_exec "
    sudo mv /tmp/${SERVICE_NAME}.service /etc/systemd/system/${SERVICE_NAME}.service &&
    sudo systemctl daemon-reload &&
    sudo systemctl enable ${SERVICE_NAME}.service &&
    sudo systemctl start ${SERVICE_NAME}.service || { echo 'Service start failed'; exit 1; }
  "
  
  # 10. Final permission check
  log "Performing final permission check..."
  remote_exec "
    # Make sure home directory is accessible
    sudo chmod a+rx /home/ubuntu
    sudo chmod a+rx $PROJECT_DIR
    
    # Restart services to apply all changes
    sudo systemctl restart nginx
    sudo systemctl restart $SERVICE_NAME
  "
  
  # 11. Verify deployment success
  log "Verifying deployment..."
  remote_exec "
    # Check if backend service is running
    systemctl is-active --quiet $SERVICE_NAME && echo 'Backend service is running' || { echo 'Backend service failed to start'; exit 1; }
    
    # Check if nginx is running
    systemctl is-active --quiet nginx && echo 'Nginx is running' || { echo 'Nginx failed to start'; exit 1; }
    
    # Check if site is accessible via curl
    curl -s -o /dev/null -w '%{http_code}' https://${DOMAIN} | grep -q 200 && echo 'Website is accessible' || echo 'Website may not be accessible yet (DNS may need time to propagate)'
  "
  
  log "Deployment completed successfully!"
  log "YourVideoAgent backend service is running at https://${DOMAIN}/api/"
  log "Frontend is accessible at https://${DOMAIN}/"
  log "WebSocket connections available at wss://${DOMAIN}/ws/"
  log "You can check service status with: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo systemctl status $SERVICE_NAME.service\""
  log "You can check nginx logs with: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo tail -f /var/log/nginx/error.log\""
  log "You can check application logs with: ssh -i \"$SSH_KEY\" $EC2_HOST \"sudo journalctl -u $SERVICE_NAME -f\""
}

main
exit 0
