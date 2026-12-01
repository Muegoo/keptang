import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // build ออกมาเป็นโฟลเดอร์ standalone ที่รันด้วย `node server.js` ตรง ๆ ได้
  // โดยไม่ต้องมี node_modules เต็มใน production image (Dockerfile ใช้สิ่งนี้)
  output: "standalone",
};

export default nextConfig;
