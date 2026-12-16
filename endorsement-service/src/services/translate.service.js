const Boom = require('@hapi/boom');
const toCoreFormat = require('../mappers/core.mapper');

const isEmpty = (value) => value === undefined || value === null || value === '';
const byKey = (key) => (a, b) => a[key] - b[key];

class TranslateService {
  constructor(templateRepository) {
    this.templates = templateRepository;
  }

  async translate(input) {
    const template = await this.templates.findActive(input.producto, input.tipoEndoso);
    if (!template) {
      throw Boom.notFound(`No hay plantilla activa para ${input.producto} / ${input.tipoEndoso}`);
    }

    const missing = template.requiredInputs.filter((name) => isEmpty(input[name]));

    const dynamicData = [...template.fields].sort(byKey('position')).map((field) => {
      let value = field.sourceField ? input[field.sourceField] : undefined;
      if (isEmpty(value)) value = field.defaultValue;
      if (field.required && isEmpty(value)) missing.push(field.sourceField || field.label);
      return { etiqueta: field.label, value: String(value ?? '') };
    });

    if (missing.length) {
      throw Boom.badData(`Faltan campos obligatorios: ${[...new Set(missing)].join(', ')}`);
    }

    const events = [...template.events]
      .sort(byKey('orderEvent'))
      .map(({ description, orderEvent }) => ({ description, orderEvent }));

    return toCoreFormat(input, template.eventDescription, dynamicData, events);
  }
}

module.exports = TranslateService;
