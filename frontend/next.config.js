/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    appDir: true,
  },
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: process.env.NODE_ENV === 'production' 
          ? 'https://your-backend-url.vercel.app/api/:path*'
          : 'http://localhost:8080/api/:path*',
      },
    ]
  },
}

module.exports = nextConfig
