import React, { useState } from 'react';
import { disputeService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/DisputeForm.css';

function DisputeForm({ tradeId, onClose, onSubmit }) {
  const [formData, setFormData] = useState({
    category: 'buyer_no_fiat',
    description: '',
    evidence: '',
  });
  const [loading, setLoading] = useState(false);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData({
      ...formData,
      [name]: value,
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (!formData.description) {
      toast.error('Please provide a description');
      return;
    }

    setLoading(true);
    try {
      await disputeService.createDispute(
        tradeId,
        '', // initiatorId will be set by backend
        formData.category,
        formData.description,
        formData.evidence
      );
      toast.success('Dispute submitted. We will review within 24 hours.');
      onSubmit();
      onClose();
    } catch (error) {
      toast.error('Failed to submit dispute: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="dispute-overlay">
      <div className="dispute-modal">
        <div className="modal-header">
          <h2>Report Issue</h2>
          <button className="close-btn" onClick={onClose}>&times;</button>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Issue Category</label>
            <select
              name="category"
              value={formData.category}
              onChange={handleChange}
              disabled={loading}
            >
              <option value="buyer_no_fiat">Buyer says fiat sent but I didn't receive it</option>
              <option value="seller_no_btc">Seller didn't send BTC after I paid fiat</option>
              <option value="fiat_reversed">My fiat payment was reversed/charged back</option>
              <option value="htlc_timeout">HTLC expired without settlement</option>
              <option value="other">Other issue</option>
            </select>
          </div>

          <div className="form-group">
            <label>Description *</label>
            <textarea
              name="description"
              value={formData.description}
              onChange={handleChange}
              placeholder="Describe what happened in detail..."
              rows="5"
              disabled={loading}
              required
            />
          </div>

          <div className="form-group">
            <label>Evidence (optional)</label>
            <textarea
              name="evidence"
              value={formData.evidence}
              onChange={handleChange}
              placeholder="Paste links to screenshots, transaction hashes, Telegram chat IDs, EcoCash reference numbers, etc."
              rows="3"
              disabled={loading}
            />
          </div>

          <div className="form-actions">
            <button
              type="button"
              className="cancel-btn"
              onClick={onClose}
              disabled={loading}
            >
              Cancel
            </button>
            <button
              type="submit"
              className="submit-btn"
              disabled={loading}
            >
              {loading ? 'Submitting...' : 'Submit Dispute'}
            </button>
          </div>
        </form>

        <div className="dispute-info">
          <h4>What happens next:</h4>
          <ul>
            <li>Our automated system analyzes the evidence</li>
            <li>Using your reputation history, we make an auto-resolution decision</li>
            <li>If auto-resolution fails, a manual review occurs (within 24 hours)</li>
            <li>You'll receive the resolution via notification</li>
          </ul>
        </div>
      </div>
    </div>
  );
}

export default DisputeForm;
