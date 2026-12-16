const test = require('node:test');
const assert = require('node:assert');
const createServer = require('../src/server');
const template = require('../src/seed-data');

const config = { port: 0, jwtSecret: 'x'.repeat(32), demoUser: 'demo', demoPassword: 'clave', corsOrigin: '*' };
const repository = {
  findActive: async (product, type) =>
    product === template.product && type === template.endorsementType ? template : null,
};
const input = {
  policyNumber: '08200000049', idEnvio: 5984, frecuencia: 'Semestral',
  tipoEndoso: 'CambioFrecuencia', producto: 'Rumbo', plan: 'PlanRumbo', moneda: 'Nuevo Sol',
  usuario: 'interface.servicios', fechaSolicitud: '2025-08-27',
  fechaCliente: '2025-08-27', fechaEfectiva: '2025-09-01',
};

const call = async (payload, authenticated = true) => {
  const server = await createServer(config, repository);
  const login = await server.inject({
    method: 'POST', url: '/api/v1/auth/login', payload: { username: 'demo', password: 'clave' },
  });
  const headers = authenticated ? { authorization: `Bearer ${login.result.token}` } : {};
  return server.inject({ method: 'POST', url: '/api/v1/endorse/translate', payload, headers });
};

test('traduce el ejemplo respetando orden y valores por defecto', async () => {
  const response = await call(input);
  assert.strictEqual(response.statusCode, 200);
  const body = JSON.parse(response.payload);
  assert.deepStrictEqual(
    body.eventEntity.dynamicData.map((d) => d.etiqueta),
    template.fields.map((f) => f.label),
  );
  assert.strictEqual(body.eventEntity.dynamicData[8].value, 'TES008');
  assert.strictEqual(body.riskUnitEntities[0].plansEntity.description, 'PlanRumbo');
  assert.strictEqual(body.eventAppliedEntities[1].description, 'AprobarEndoso');
});

test('rechaza una solicitud sin token', async () => {
  assert.strictEqual((await call(input, false)).statusCode, 401);
});

test('responde 404 si no existe plantilla', async () => {
  assert.strictEqual((await call({ ...input, producto: 'Otro' })).statusCode, 404);
});

test('responde 422 e indica el campo faltante', async () => {
  const { usuario, ...incomplete } = input;
  const response = await call(incomplete);
  assert.strictEqual(response.statusCode, 422);
  assert.match(response.result.message, /usuario/);
});

test('responde 400 si el formato es inválido', async () => {
  assert.strictEqual((await call({ ...input, fechaEfectiva: '01/09/2025' })).statusCode, 400);
});
