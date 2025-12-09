import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import CreateBot from './pages/CreateBot';
import BotPreview from './pages/BotPreview';

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<CreateBot />} />
        <Route path="/bot/:id" element={<BotPreview />} />
      </Routes>
    </Router>
  );
}

export default App;
