import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { userService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/Home.css';

function Home({ currentUser, onLogin }) {
  const [telegramId, setTelegramId] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleLogin = async (e) => {
    e.preventDefault();
    if (!telegramId || !displayName) {
      toast.error('Please fill in all fields');
      return;
    }

    setLoading(true);
    try {
      const response = await userService.getOrCreateUser(telegramId, displayName);
      onLogin(response.data);
      toast.success('Logged in successfully!');
      navigate('/orders');
    } catch (error) {
      toast.error('Login failed: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  if (currentUser) {
    return (
      <div className="home-container">
        <div className="hero">
          <h1>Welcome back, {currentUser.display_name}!</h1>
          <p>Your non-custodial Bitcoin escrow platform for Zimbabwe</p>
          <button className="cta-button" onClick={() => navigate('/orders')}>
            Browse Orders
          </button>
          <button className="cta-button secondary" onClick={() => navigate('/create-order')}>
            Create Order
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="home-container">
      <div className="hero">
        <h1>⚡ Zimbabwe Bitcoin Escrow</h1>
        <p className="tagline">
          Non-custodial P2P trading using Lightning Network 3-signature escrow
        </p>

        <div className="features">
          <div className="feature">
            <h3>🔐 Non-Custodial</h3>
            <p>Your keys, your BTC. We never hold your funds.</p>
          </div>
          <div className="feature">
            <h3>⚡ Lightning Fast</h3>
            <p>Settle trades in minutes via Lightning Network.</p>
          </div>
          <div className="feature">
            <h3>🛡️ Protected</h3>
            <p>3-signature escrow with automated dispute resolution.</p>
          </div>
          <div className="feature">
            <h3>🇿🇼 Local</h3>
            <p>Pay via EcoCash, cash meetings, or bank transfers.</p>
          </div>
        </div>

        <div className="login-form">
          <h2>Get Started</h2>
          <form onSubmit={handleLogin}>
            <div className="form-group">
              <label>Telegram ID</label>
              <input
                type="text"
                placeholder="Your Telegram username or ID"
                value={telegramId}
                onChange={(e) => setTelegramId(e.target.value)}
                disabled={loading}
              />
            </div>
            <div className="form-group">
              <label>Display Name</label>
              <input
                type="text"
                placeholder="Your trading name"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                disabled={loading}
              />
            </div>
            <button type="submit" className="submit-btn" disabled={loading}>
              {loading ? 'Logging In...' : 'Login'}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}

export default Home;
