import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { ToastContainer } from 'react-toastify';
import 'react-toastify/dist/ReactToastify.css';
import './App.css';

import Navigation from './components/Navigation';
import Home from './pages/Home';
import OrderBook from './pages/OrderBook';
import TradeDetail from './pages/TradeDetail';
import UserProfile from './pages/UserProfile';
import MyTrades from './pages/MyTrades';
import CreateOrder from './pages/CreateOrder';
import PaymentModal from './components/PaymentModal';
import DisputeForm from './components/DisputeForm';

function App() {
  const [currentUser, setCurrentUser] = useState(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    // Check if user is logged in (from localStorage)
    const userStr = localStorage.getItem('current_user');
    if (userStr) {
      try {
        setCurrentUser(JSON.parse(userStr));
      } catch (e) {
        localStorage.removeItem('current_user');
      }
    }
  }, []);

  const handleLogin = (user) => {
    setCurrentUser(user);
    localStorage.setItem('current_user', JSON.stringify(user));
  };

  const handleLogout = () => {
    setCurrentUser(null);
    localStorage.removeItem('current_user');
  };

  return (
    <Router>
      <div className="App">
        <Navigation currentUser={currentUser} onLogout={handleLogout} />
        
        <main className="main-content">
          <Routes>
            <Route path="/" element={<Home currentUser={currentUser} onLogin={handleLogin} />} />
            <Route path="/orders" element={<OrderBook />} />
            <Route path="/create-order" element={currentUser ? <CreateOrder userId={currentUser.id} /> : <Navigate to="/" />} />
            <Route path="/trades/:id" element={<TradeDetail currentUser={currentUser} />} />
            <Route path="/my-trades" element={currentUser ? <MyTrades userId={currentUser.id} /> : <Navigate to="/" />} />
            <Route path="/profile/:id" element={<UserProfile currentUser={currentUser} />} />
          </Routes>
        </main>

        <ToastContainer position="bottom-right" autoClose={5000} />
      </div>
    </Router>
  );
}

export default App;
