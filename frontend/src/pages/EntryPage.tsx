import { useNavigate } from "react-router-dom";
import { useState } from "react";

const EntryPage = () => {
  const [slateId, setSlateId] = useState("");
  const navigate = useNavigate();

  const openSlate = () => {
    const id = slateId.trim();
    if (id) {
      navigate(`/${id}`);
    }
  };

  return (
    <main>
      <h1>Slate</h1>

      <input
        value={slateId}
        onChange={(e) => setSlateId(e.target.value)}
        placeholder="slate id"
      />

      <button onClick={openSlate}>Open</button>
    </main>
  );
};

export default EntryPage;
