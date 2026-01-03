import { getSlateById, insertSlate, updateSlateById } from "../repositories/slates.repository";

type UpdateSlateParams = {
  id: string;
  content: string;
  version: number;
  isForced?: boolean;
};

export const getSlate = async (id: string) => {
  const slate = await getSlateById(id);
  return slate
    ? { ok: true, slate }
    : { ok: false, notFound: true };
}

export const createSlate = async (id: string) => {
  try {
    const slate = await insertSlate(id);
    return { ok: true, slate };
  } catch (err: any) {
    if (err.code === "23505") {
      return { ok: false, alreadyExists: true };
    }
    throw err;
  }
};

export const updateSlate = async ({
  id,
  content,
  version,
  isForced = false,
}: UpdateSlateParams) => {
  const slate = await getSlateById(id);

  if (slate === null) {
    return { ok: false, notFound: true };
  }

  if (!isForced && slate.version !== version) {
    return { ok: false, conflict: true };
  }

  const newVersion = await updateSlateById(id, content);
  return { ok: true, version: newVersion };
};
