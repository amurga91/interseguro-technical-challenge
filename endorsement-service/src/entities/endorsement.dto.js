const Joi = require('joi');

const text = Joi.string().trim().max(100);
const date = Joi.string().pattern(/^\d{4}-\d{2}-\d{2}$/);

// unknown(true): una plantilla nueva puede usar campos nuevos sin cambiar código
const endorsementSchema = Joi.object({
  policyNumber: text.required(),
  producto: text.required(),
  tipoEndoso: text.required(),
  idEnvio: Joi.number().integer().positive(),
  frecuencia: text,
  plan: text,
  moneda: text,
  usuario: text,
  fechaSolicitud: date,
  fechaCliente: date,
  fechaEfectiva: date,
}).unknown(true);

module.exports = { endorsementSchema };
