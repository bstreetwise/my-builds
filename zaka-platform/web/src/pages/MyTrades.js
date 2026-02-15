import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { tradeService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/MyTrades.css';

function MyTrades({ userId }) {
  const [trades, setTrades] = useState([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState('');

  useEffect(() => {
    fetchTrades();
  }, [filter]);

  const fetchTrades = async () => {
    setLoading(true);
    try {
      const response = await tradeService.getUserTrades(userId, filter);
      setTrades(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch trades');
    } finally {
      setLoading(false);
    }
  };

  const getStatusColor = (status) => {
    const colors = {
      'open': '#3498db',
      'matched': '#f39c12',
      'escrow_locked': '#e74c3c',
      'fiat_sent': '#16a085',
      'settled': '#27ae60',
      'disputed': '#c0392b',
      'cancelled': '#95a5a6',
    };
    return colors[status] || '#95a5a6';
  };

  return (
    <div className="my-trades-container">
      <h1>My Trades</h1>

      <div className="filter-section">
        <button
          className={`filter-btn ${filter === '' ? 'active' : ''}`}
          onClick={() => setFilter('')}
        >
          All
        </button>
        <button
          className={`filter-btn ${filter === 'open' ? 'active' : ''}`}
          onClick={() => setFilter('open')}
        >
          Open
        </button>
        <button
          className={`filter-btn ${filter === 'settled' ? 'active' : ''}`}
          onClick={() => setFilter('settled')}
        >
          Settled
        </button>
        <button
          className={`filter-btn ${filter === 'disputed' ? 'active' : ''}`}
          onClick={() => setFilter('disputed')}
        >
          Disputed
        </button>
      </div>

      {loading ? (
        <p>Loading trades...</p>
      ) : trades.length === 0 ? (
        <div className="no-trades">
          <p>No trades yet. Start by browsing orders!</p>
          <Link to="/orders" className="browse-btn">
            Browse Orders
          </Link>
        </div>
      ) : (
        <div className="trades-list">
          {trades.map((trade) => (
            <Link key={trade.id} to={`/trades/${trade.id}`} className="trade-item">
              <div className="trade-header">
                <span className="trade-amount">{(trade.btc_amount_sat / 100_000_000).toFixed(8)} BTC</span>
                <span
                  className="trade-status"
                  style={{ backgroundColor: getStatusColor(trade.status) }}
                >
                  {trade.status}
                </span>
              </div>
              <div className="trade-body">
                <p>{trade.fiat_amount.toFixed(2)} {trade.fiat_currency}</p>
                <p className="payment-method">{trade.payment_method.replace('_', ' ')}</p>
              </div>
              <div className="trade-footer">
                <small>{new Date(trade.created_at).toLocaleDateString()}</small>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

export default MyTrades;
