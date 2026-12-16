const Joi = require('joi');
const { endorsementSchema } = require('../entities/endorsement.dto');

const failAction = (request, h, error) => {
  throw error;
};

module.exports = (auth, endorse) => [
  { method: 'GET', path: '/health', options: { auth: false }, handler: () => ({ status: 'ok' }) },
  {
    method: 'POST',
    path: '/api/v1/auth/login',
    options: {
      auth: false,
      validate: {
        payload: Joi.object({
          username: Joi.string().required(),
          password: Joi.string().required(),
        }),
        failAction,
      },
    },
    handler: auth.login,
  },
  {
    method: 'POST',
    path: '/api/v1/endorse/translate',
    options: { validate: { payload: endorsementSchema, failAction } },
    handler: endorse.translate,
  },
];
