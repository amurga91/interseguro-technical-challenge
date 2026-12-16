class TemplateRepository {
  constructor(dataSource) {
    this.repository = dataSource.getRepository('Template');
  }

  findActive(product, endorsementType) {
    return this.repository.findOne({
      where: { product, endorsementType, active: true },
      relations: { fields: true, events: true },
    });
  }
}

module.exports = TemplateRepository;
