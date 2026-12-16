const crypto = require('node:crypto');
const Boom = require('@hapi/boom');
const Jwt = require('@hapi/jwt');

const hash = (value) => crypto.createHash('sha256').update(value).digest();
const same = (a, b) => crypto.timingSafeEqual(hash(a), hash(b));

module.exports = (config) => ({
  login: (request) => {
    const { username, password } = request.payload;
    const userOk = same(username, config.demoUser);
    const passwordOk = same(password, config.demoPassword);
    if (!userOk || !passwordOk) throw Boom.unauthorized('Credenciales inválidas');

    const token = Jwt.token.generate(
      { sub: username },
      { key: config.jwtSecret, algorithm: 'HS256' },
      { ttlSec: 3600 },
    );
    return { token, expiresIn: 3600 };
  },
});
