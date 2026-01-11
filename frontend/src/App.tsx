import { Routes, Route } from "react-router-dom";
import { EntryPage } from "./pages/EntryPage";
import { SlatePage } from "./pages/SlatePage";

const App = () => {
  return (
    <Routes>
      <Route path="/" element={<EntryPage />} />
      <Route path="/:id" element={<SlatePage />} />
    </Routes>
  );
};

export default App;
