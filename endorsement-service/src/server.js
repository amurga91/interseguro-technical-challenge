const Hapi = require('@hapi/hapi');
const Jwt = require('@hapi/jwt');
const TranslateService = require('./services/translate.service');
const authController = require('./controllers/auth.controller');
const endorseController = require('./controllers/endorse.controller');
const routes = require('./routes');

module.exports = async (config, templateRepository) => {
  const server = Hapi.server({
    port: config.port,
    host: '0.0.0.0',
    routes: { cors: { origin: [config.corsOrigin] } },
  });

  await server.register(Jwt);
  server.auth.strategy('jwt', 'jwt', {
    keys: { key: config.jwtSecret, algorithms: ['HS256'] },
    verify: { aud: false, iss: false, sub: false, maxAgeSec: 3600 },
    validate: (artifacts) => ({ isValid: true, credentials: artifacts.decoded.payload }),
  });
  server.auth.default('jwt');

  const service = new TranslateService(templateRepository);
  server.route(routes(authController(config), endorseController(service)));
  return server;
};
