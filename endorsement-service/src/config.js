const required = (name) => {
  const value = process.env[name];
  if (!value) throw new Error(`Falta la variable de entorno ${name}`);
  return value;
};

module.exports = () => ({
  port: Number(process.env.PORT || 3000),
  databaseUrl: required('DATABASE_URL'),
  jwtSecret: required('JWT_SECRET'),
  demoUser: required('DEMO_USER'),
  demoPassword: required('DEMO_PASSWORD'),
  corsOrigin: process.env.CORS_ORIGIN || 'http://localhost:5173',
});
