/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  async rewrites() {
    const backend = process.env.ADMIN_API_SERVER || (process.env.NODE_ENV === 'production' ? 'http://gateway:8081' : 'http://localhost:8081');
    return [
      {
        source: '/api/v1/:path*',
        destination: `${backend}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;
