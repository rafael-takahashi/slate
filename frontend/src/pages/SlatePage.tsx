import { useParams } from "react-router-dom";

const SlatePage = () => {
  const { id } = useParams<{ id: string }>();

  if (!id) {
    return <main>Invalid slate</main>;
  }

  return (
    <main>
      <h1>Slate: {id}</h1>
      <textarea />
    </main>
  );
};

export default SlatePage;
