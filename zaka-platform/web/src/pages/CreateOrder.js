import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { tradeService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/CreateOrder.css';

function CreateOrder({ userId }) {
  const [orderData, setOrderData] = useState({
    btc_amount_sat: '',
    fiat_amount: '',
    fiat_currency: 'ZWL',
    payment_method: 'ecocash',
    order_type: 'sell',
  });
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleChange = (e) => {
    const { name, value } = e.target;
    setOrderData({
      ...orderData,
      [name]: name === 'btc_amount_sat' || name === 'fiat_amount' ? parseFloat(value) : value,
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!orderData.btc_amount_sat || !orderData.fiat_amount) {
      toast.error('Please fill in all fields');
      return;
    }

    setLoading(true);
    try {
      const response = await tradeService.createTrade({
        user_id: userId,
        ...orderData,
      });
      toast.success('Order created successfully!');
      navigate(`/trades/${response.data.id}`);
    } catch (error) {
      toast.error('Failed to create order: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const calculateRate = () => {
    if (orderData.btc_amount_sat && orderData.fiat_amount) {
      const satoshis = orderData.btc_amount_sat;
      const rate = orderData.fiat_amount / (satoshis / 100_000_000);
      return rate.toFixed(2);
    }
    return '0';
  };

  return (
    <div className="create-order-container">
      <h1>Create New Order</h1>
      
      <form onSubmit={handleSubmit} className="order-form">
        <div className="form-section">
          <h2>Bitcoin Amount</h2>
          <div className="form-group">
            <label>BTC Amount (in satoshis)</label>
            <input
              type="number"
              name="btc_amount_sat"
              value={orderData.btc_amount_sat}
              onChange={handleChange}
              placeholder="1000000"
              disabled={loading}
              min="1000"
            />
            <small>{(orderData.btc_amount_sat / 100_000_000 || 0).toFixed(8)} BTC</small>
          </div>
        </div>

        <div className="form-section">
          <h2>Fiat Amount</h2>
          <div className="form-group">
            <label>Currency</label>
            <select
              name="fiat_currency"
              value={orderData.fiat_currency}
              onChange={handleChange}
              disabled={loading}
            >
              <option value="ZWL">ZWL (Zimbabwean Dollar)</option>
              <option value="USD">USD (US Dollar)</option>
              <option value="GBP">GBP (British Pound)</option>
            </select>
          </div>

          <div className="form-group">
            <label>Fiat Amount</label>
            <input
              type="number"
              name="fiat_amount"
              value={orderData.fiat_amount}
              onChange={handleChange}
              placeholder="50000"
              disabled={loading}
              min="1"
              step="0.01"
            />
          </div>

          <div className="form-group">
            <label>Exchange Rate</label>
            <input
              type="text"
              value={`${calculateRate()} ${orderData.fiat_currency}/BTC`}
              disabled
              readOnly
            />
          </div>
        </div>

        <div className="form-section">
          <h2>Payment Method</h2>
          <div className="form-group">
            <label>Payment Method</label>
            <select
              name="payment_method"
              value={orderData.payment_method}
              onChange={handleChange}
              disabled={loading}
            >
              <option value="ecocash">EcoCash</option>
              <option value="cash_meeting">Cash Meeting</option>
            </select>
          </div>
        </div>

        <div className="form-section">
          <h2>Order Type</h2>
          <div className="form-group">
            <label>I am...</label>
            <div className="radio-group">
              <label>
                <input
                  type="radio"
                  name="order_type"
                  value="buy"
                  checked={orderData.order_type === 'buy'}
                  onChange={handleChange}
                  disabled={loading}
                />
                Buying BTC (Selling Fiat)
              </label>
              <label>
                <input
                  type="radio"
                  name="order_type"
                  value="sell"
                  checked={orderData.order_type === 'sell'}
                  onChange={handleChange}
                  disabled={loading}
                />
                Selling BTC (Buying Fiat)
              </label>
            </div>
          </div>
        </div>

        <button type="submit" className="submit-btn" disabled={loading}>
          {loading ? 'Creating Order...' : 'Create Order'}
        </button>
      </form>
    </div>
  );
}

export default CreateOrder;
