require('reflect-metadata');
const { DataSource } = require('typeorm');
const models = require('./models');

module.exports = (url, options = {}) =>
  new DataSource({ type: 'postgres', url, entities: Object.values(models), ...options });
