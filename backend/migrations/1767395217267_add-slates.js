export const up = (pgm) => {
  pgm.createTable("slates", {
    id: {
      type: "varchar(128)",
      primaryKey: true,
    },
    content: {
      type: "text",
      notNull: true,
      default: "",
    },
    version: {
      type: "bigint",
      notNull: true,
      default: 0,
    },
    updated_at: {
      type: "timestamp",
      notNull: true,
      default: pgm.func("now()"),
    },
  });
};

export const down = (pgm) => {
  pgm.dropTable("slates");
};
