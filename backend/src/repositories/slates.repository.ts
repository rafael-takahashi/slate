import { pool } from "../db";

export const getSlateById = async (id: string) => {
  const result = await pool.query(
    `
    SELECT id, content, version, updated_at
    FROM slates
    WHERE id = $1
    `,
    [id]
  );

  if (result.rowCount === 0) return null;

  return result.rows[0];
};

export const insertSlate = async (id: string) => {
  const result = await pool.query(
    `
    INSERT INTO slates (id)
    VALUES ($1)
    RETURNING id, content, version, updated_at
    `,
    [id]
  );

  return result.rows[0];
};

export const updateSlateById = async (
  id: string,
  content: string
) => {
  const result = await pool.query(
    `
    UPDATE slates
    SET content = $1,
        version = version + 1,
        updated_at = NOW()
    WHERE id = $2
    RETURNING version
    `,
    [content, id]
  );

  if (result.rowCount === 0) return null;

  return result.rows[0].version;
};
