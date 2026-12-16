const loadConfig = require('./config');
const createDataSource = require('./data-source');
const TemplateRepository = require('./repositories/template.repository');
const createServer = require('./server');

(async () => {
  const config = loadConfig();
  const dataSource = await createDataSource(config.databaseUrl).initialize();
  const server = await createServer(config, new TemplateRepository(dataSource));
  await server.start();
  console.log(`API escuchando en el puerto ${config.port}`);
})().catch((error) => {
  console.error(error);
  process.exit(1);
});
