#!/bin/bash

echo "🚀 Setting up TinyURL Service..."

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker and try again."
    exit 1
fi

# Check if .env exists, if not copy from example
if [ ! -f .env ]; then
    echo "📝 Creating .env file from .env.example..."
    cp .env.example .env
    echo "✅ .env file created. You may want to edit it with your own values."
else
    echo "📝 .env file already exists."
fi

# Start services
echo "🐳 Starting Docker services..."
docker compose up -d

# Wait for services to be ready
echo "⏳ Waiting for services to start..."
sleep 10

# Initialize database
echo "🗄️ Initializing database..."
docker compose exec postgres psql -U postgres -d tiny_url -f /docker-entrypoint-initdb.d/init.sql

# Test the service
echo "🧪 Testing the service..."
HEALTH_CHECK=$(curl -s http://localhost:3000/health | jq -r '.status' 2>/dev/null)

if [ "$HEALTH_CHECK" = "ok" ]; then
    echo "✅ Service is running successfully!"
    echo ""
    echo "📋 Quick commands to try:"
    echo "1. Health check:"
    echo "   curl http://localhost:3000/health"
    echo ""
    echo "2. Create short URL:"
    echo "   curl -X POST http://localhost:3000/api/v1/shorten \\"
    echo "     -H \"Content-Type: application/json\" \\"
    echo "     -H \"Authorization: Bearer your-secret-api-key-here\" \\"
    echo "     -d '{\"url\": \"https://example.com\"}'"
    echo ""
    echo "3. View logs:"
    echo "   docker compose logs -f"
    echo ""
    echo "4. Stop services:"
    echo "   docker compose down"
else
    echo "❌ Service is not responding correctly. Check logs with: docker compose logs"
    exit 1
fi
