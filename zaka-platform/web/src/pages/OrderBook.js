import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { tradeService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/OrderBook.css';

function OrderBook() {
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState({ paymentMethod: '', currency: '' });

  useEffect(() => {
    fetchOrders();
  }, [filter]);

  const fetchOrders = async () => {
    setLoading(true);
    try {
      const response = await tradeService.listOpenOrders(
        filter.paymentMethod,
        filter.currency
      );
      setOrders(response.data || []);
    } catch (error) {
      toast.error('Failed to fetch orders');
    } finally {
      setLoading(false);
    }
  };

  const formatNumber = (num) => {
    return new Intl.NumberFormat('en-US', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 2,
    }).format(num);
  };

  return (
    <div className="orderbook-container">
      <h1>Active Orders</h1>

      <div className="filters">
        <select
          value={filter.paymentMethod}
          onChange={(e) => setFilter({ ...filter, paymentMethod: e.target.value })}
        >
          <option value="">All Payment Methods</option>
          <option value="ecocash">EcoCash</option>
          <option value="cash_meeting">Cash Meeting</option>
        </select>

        <select
          value={filter.currency}
          onChange={(e) => setFilter({ ...filter, currency: e.target.value })}
        >
          <option value="">All Currencies</option>
          <option value="ZWL">ZWL</option>
          <option value="USD">USD</option>
          <option value="GBP">GBP</option>
        </select>
      </div>

      {loading ? (
        <div className="loading">Loading orders...</div>
      ) : orders.length === 0 ? (
        <div className="no-orders">
          <p>No open orders yet. Be the first to create one!</p>
          <Link to="/create-order" className="create-btn">
            Create Order
          </Link>
        </div>
      ) : (
        <div className="orders-grid">
          {orders.map((order) => (
            <div key={order.id} className="order-card">
              <div className="order-header">
                <h3>BTC {formatNumber(order.btc_amount_sat / 100_000_000)}</h3>
                <span className="type">Buy/Sell</span>
              </div>
              <div className="order-details">
                <p>
                  <strong>Price:</strong> {formatNumber(order.rate)} {order.fiat_currency} per satoshi
                </p>
                <p>
                  <strong>Amount:</strong> {formatNumber(order.fiat_amount)} {order.fiat_currency}
                </p>
                <p>
                  <strong>Payment:</strong> {order.payment_method.replace('_', ' ')}
                </p>
              </div>
              <Link to={`/trades/${order.id}`} className="view-btn">
                View Order
              </Link>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default OrderBook;
