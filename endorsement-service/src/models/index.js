const { EntitySchema } = require('typeorm');

const id = { type: Number, primary: true, generated: true };
const child = { type: 'many-to-one', target: 'Template', onDelete: 'CASCADE', nullable: false };

const Template = new EntitySchema({
  name: 'Template',
  columns: {
    id,
    product: { type: String },
    endorsementType: { type: String },
    version: { type: Number, default: 1 },
    active: { type: Boolean, default: true },
    eventDescription: { type: String },
    requiredInputs: { type: 'simple-json' },
  },
  uniques: [{ columns: ['product', 'endorsementType', 'version'] }],
  indices: [{ columns: ['product', 'endorsementType'], unique: true, where: '"active" = true' }],
  relations: {
    fields: { type: 'one-to-many', target: 'TemplateField', inverseSide: 'template', cascade: true },
    events: { type: 'one-to-many', target: 'TemplateEvent', inverseSide: 'template', cascade: true },
  },
});

const TemplateField = new EntitySchema({
  name: 'TemplateField',
  columns: {
    id,
    label: { type: String },
    sourceField: { type: String, nullable: true },
    defaultValue: { type: String, nullable: true },
    required: { type: Boolean, default: false },
    position: { type: Number },
  },
  relations: { template: child },
});

const TemplateEvent = new EntitySchema({
  name: 'TemplateEvent',
  columns: { id, description: { type: String }, orderEvent: { type: Number } },
  relations: { template: child },
});

module.exports = { Template, TemplateField, TemplateEvent };
