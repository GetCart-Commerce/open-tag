/** @type {import('next').NextConfig} */
const config = {
  output: "standalone",
  outputFileTracingRoot: process.cwd() + "/../..",
  transpilePackages: ["@open-tag/ui", "@open-tag/api-client"],
};
export default config;
