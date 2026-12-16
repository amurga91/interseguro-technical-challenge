const createDataSource = require('./data-source');
const data = require('./seed-data');

(async () => {
  // synchronize crea las tablas; en producción se usarían migraciones
  const dataSource = await createDataSource(process.env.DATABASE_URL, { synchronize: true }).initialize();
  const templates = dataSource.getRepository('Template');
  const { product, endorsementType, version } = data;
  if (await templates.findOne({ where: { product, endorsementType, version } })) {
    console.log('La plantilla ya existe');
  } else {
    await templates.save(data);
    console.log('Plantilla cargada');
  }
  await dataSource.destroy();
})().catch((error) => {
  console.error(error);
  process.exit(1);
});
