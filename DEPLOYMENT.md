# Status Page Application - Deployment Guide

This guide covers deploying both the Go backend and Next.js frontend to platforms that support persistent connections and WebSockets.

## Prerequisites

- [GitHub Account](https://github.com)
- [PostgreSQL Database](https://supabase.com or [Neon](https://neon.tech) recommended)
- [Docker](https://docker.com) (for backend deployment)
- [Vercel Account](https://vercel.com) (for frontend only)

## Database Setup

### Option 1: Supabase (Recommended)

1. Go to [supabase.com](https://supabase.com) and create an account
2. Create a new project
3. Go to Settings > Database
4. Copy the connection string
5. Format: `postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres`

### Option 2: Neon

1. Go to [neon.tech](https://neon.tech) and create an account
2. Create a new project
3. Copy the connection string from the dashboard

## Backend Deployment Options

Since the backend requires WebSocket support and persistent connections, we'll deploy it on platforms that support these features.

### Option 1: Railway (Recommended)

Railway supports persistent connections and is easy to deploy.

1. **Install Railway CLI**
   ```bash
   npm install -g @railway/cli
   ```

2. **Login to Railway**
   ```bash
   railway login
   ```

3. **Deploy Backend**
   ```bash
   cd status-page-application/backend
   railway init
   railway up
   ```

4. **Set Environment Variables**
   ```bash
   railway variables set DATABASE_URL="your-postgres-connection-string"
   railway variables set PORT="8080"
   ```

5. **Get Backend URL**
   ```bash
   railway status
   ```
   Note the deployment URL (e.g., `https://your-app.railway.app`)

### Option 2: Render

Render supports persistent connections and has a free tier.

1. Go to [render.com](https://render.com) and create an account
2. Click "New +" and select "Web Service"
3. Connect your GitHub repository
4. Configure:
   - **Name**: status-page-backend
   - **Environment**: Go
   - **Build Command**: `go build -o main .`
   - **Start Command**: `./main`
   - **Root Directory**: `backend`
5. Add environment variables:
   - `DATABASE_URL`: Your PostgreSQL connection string
   - `PORT`: `8080`
6. Deploy

### Option 3: DigitalOcean App Platform

1. Go to [DigitalOcean](https://digitalocean.com) and create an account
2. Navigate to Apps > Create App
3. Connect your GitHub repository
4. Configure the backend service:
   - **Source Directory**: `backend`
   - **Build Command**: `go build -o main .`
   - **Run Command**: `./main`
5. Add environment variables
6. Deploy

### Option 4: Self-Hosted (VPS)

1. **Set up a VPS** (DigitalOcean, Linode, AWS EC2)
2. **Install Docker and Docker Compose**
   ```bash
   # Install Docker
   curl -fsSL https://get.docker.com -o get-docker.sh
   sudo sh get-docker.sh
   
   # Install Docker Compose
   sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
   sudo chmod +x /usr/local/bin/docker-compose
   ```

3. **Clone and Deploy**
   ```bash
   git clone <your-repo-url>
   cd status-page-application/backend
   
   # Set environment variables
   export DATABASE_URL="your-postgres-connection-string"
   
   # Build and run with Docker
   docker-compose up -d
   ```

4. **Set up Reverse Proxy** (Nginx)
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;
       
       location / {
           proxy_pass http://localhost:8080;
           proxy_http_version 1.1;
           proxy_set_header Upgrade $http_upgrade;
           proxy_set_header Connection 'upgrade';
           proxy_set_header Host $host;
           proxy_cache_bypass $http_upgrade;
       }
   }
   ```

## Frontend Deployment

The frontend can still be deployed on Vercel since it doesn't require persistent connections.

### 1. Prepare Frontend Code

```bash
cd status-page-application/frontend
```

### 2. Install Dependencies

```bash
npm install
```

### 3. Update API Configuration

Edit `next.config.js`:

```javascript
/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    appDir: true,
  },
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'https://your-backend-url.com/api/:path*',
      },
    ]
  },
}

module.exports = nextConfig
```

Replace `your-backend-url.com` with your actual backend URL.

### 4. Deploy to Vercel

```bash
# Deploy
vercel --prod

# Follow the prompts:
# - Set project name: status-page-frontend
# - Set root directory: ./frontend
# - Override settings: No
```

### 5. Configure Environment Variables

In Vercel dashboard:

1. Go to your project
2. Navigate to Settings > Environment Variables
3. Add:
   - `NEXT_PUBLIC_API_URL`: Your backend URL

## Local Development with Docker

### Quick Start

```bash
cd status-page-application/backend
docker-compose up -d
```

This will start:
- PostgreSQL database on port 5432
- Go backend on port 8080
- WebSocket endpoint at `ws://localhost:8080/ws`

### Access the Application

- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health
- **WebSocket**: ws://localhost:8080/ws

## Testing the Deployment

### 1. Test Backend Health

```bash
curl https://your-backend-url.com/health
```

Expected response:
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T00:00:00Z",
  "version": "1.0.0"
}
```

### 2. Test WebSocket Connection

```bash
# Using wscat (install with: npm install -g wscat)
wscat -c ws://your-backend-url.com/ws
```

### 3. Create Test Organization

```bash
curl -X POST https://your-backend-url.com/api/organizations \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Demo Company",
    "slug": "demo",
    "description": "A demo organization for testing"
  }'
```

### 4. Create Test Service

```bash
curl -X POST https://your-backend-url.com/api/services \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Website",
    "description": "Main company website",
    "status": "operational",
    "uptime": 99.9,
    "organization_id": "ORGANIZATION_ID_FROM_STEP_3"
  }'
```

### 5. Test Public Status Page

Visit: `https://your-backend-url.com/api/public/status/demo`

### 6. Test Frontend

Visit your frontend URL and:
1. Enter "demo" as the organization slug
2. Click "Load"
3. Verify the status page displays correctly
4. Check that WebSocket updates work in real-time

## Production Considerations

### 1. Custom Domain

Set up a custom domain for your backend:
- **Railway**: Add custom domain in project settings
- **Render**: Add custom domain in service settings
- **Self-hosted**: Configure DNS and SSL certificates

### 2. SSL/HTTPS

Ensure your backend supports HTTPS:
- **Railway/Render**: Automatic SSL
- **Self-hosted**: Use Let's Encrypt or similar

### 3. Environment Variables

Ensure all environment variables are set in production:
- `DATABASE_URL`
- `PORT` (usually 8080)

### 4. Database Optimization

For production databases:
- Enable connection pooling
- Set appropriate connection limits
- Monitor performance metrics
- Enable SSL connections

### 5. Monitoring

Set up monitoring for:
- Application health and uptime
- Database connection health
- API response times
- Error rates
- WebSocket connection count

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Verify `DATABASE_URL` is correct
   - Check database is accessible from your hosting platform
   - Verify SSL settings if required

2. **WebSocket Connection Issues**
   - Check if your hosting platform supports WebSockets
   - Verify CORS configuration
   - Check firewall and network settings

3. **Build Failures**
   - Check Go version compatibility
   - Verify all dependencies are available
   - Check build logs for specific errors

4. **Port Issues**
   - Ensure the correct port is exposed
   - Check if your hosting platform requires specific port configuration

### Debug Commands

```bash
# Check backend logs (Railway)
railway logs

# Check backend logs (Render)
# Use the Render dashboard

# Check backend logs (Docker)
docker-compose logs app

# Test WebSocket locally
wscat -c ws://localhost:8080/ws

# Test API endpoints
curl -v http://localhost:8080/health
```

## Security Considerations

1. **Environment Variables**
   - Never commit sensitive data to Git
   - Use your hosting platform's environment variable system
   - Rotate database passwords regularly

2. **API Security**
   - Implement JWT authentication
   - Add rate limiting per user
   - Validate all inputs
   - Use HTTPS in production

3. **Database Security**
   - Use SSL connections
   - Restrict database access
   - Regular security updates
   - Use strong passwords

## Scaling

### Automatic Scaling

Most platforms automatically scale based on:
- Request volume
- Resource usage
- Traffic patterns

### Manual Scaling

For high-traffic applications:
- Use paid tiers with more resources
- Implement caching strategies
- Consider database read replicas
- Use CDN for static assets

## Support

For deployment issues:
1. Check your hosting platform's documentation
2. Review build and runtime logs
3. Test locally first
4. Contact your hosting platform's support

## Next Steps

After successful deployment:

1. **Add Authentication**: Implement JWT-based auth
2. **Add Monitoring**: Set up logging and metrics
3. **Add Caching**: Implement Redis or similar
4. **Add Tests**: Write unit and integration tests
5. **Add CI/CD**: Set up automated testing and deployment
6. **Add SSL**: Ensure HTTPS is properly configured
7. **Add Domain**: Set up custom domain and DNS
