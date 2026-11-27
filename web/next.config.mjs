/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
  transpilePackages: ['lightningcss'],
  async rewrites() {
    const backend = process.env.ADMIN_API_SERVER || (process.env.NODE_ENV === 'production' ? 'http://gateway:8081' : 'http://localhost:8081');
    const dataPlane = process.env.DATA_PLANE_SERVER || (process.env.NODE_ENV === 'production' ? 'http://gateway:8080' : 'http://localhost:8080');
    return [
      {
        source: '/api/v1/:path*',
        destination: `${backend}/api/v1/:path*`,
      },
      {
        source: '/v1/:path*',
        destination: `${dataPlane}/v1/:path*`,
      },
      {
        source: '/healthz',
        destination: `${backend}/healthz`,
      },
    ];
  },
};

export default nextConfig;
