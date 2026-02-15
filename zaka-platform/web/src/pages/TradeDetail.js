import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { tradeService, escrowService, paymentService } from '../services/api';
import { toast } from 'react-toastify';
import QRCode from 'qrcode.react';
import Countdown from 'react-countdown';
import PaymentModal from '../components/PaymentModal';
import DisputeForm from '../components/DisputeForm';
import '../styles/TradeDetail.css';

function TradeDetail({ currentUser }) {
  const { id } = useParams();
  const [trade, setTrade] = useState(null);
  const [loading, setLoading] = useState(true);
  const [step, setStep] = useState('created'); // created -> escrow_locked -> fiat_sent -> settled
  const [showPaymentModal, setShowPaymentModal] = useState(false);
  const [showDisputeForm, setShowDisputeForm] = useState(false);
  const [invoice, setInvoice] = useState(null);

  useEffect(() => {
    fetchTrade();
    const interval = setInterval(fetchTrade, 5000); // Poll every 5 seconds
    return () => clearInterval(interval);
  }, [id]);

  const fetchTrade = async () => {
    try {
      const response = await tradeService.getTrade(id);
      setTrade(response.data);
      setStep(response.data.status);
    } catch (error) {
      toast.error('Failed to fetch trade');
    } finally {
      setLoading(false);
    }
  };

  const handleStartTrade = async () => {
    try {
      setLoading(true);
      // Create escrow
      const escrowRes = await escrowService.createEscrow(id);
      setInvoice(escrowRes.data.invoice);
      
      // Confirm trade start
      await tradeService.startTrade(id);
      
      toast.success('Trade started! Invoice generated.');
      setStep('escrow_locked');
      fetchTrade();
    } catch (error) {
      toast.error('Failed to start trade: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const handleConfirmFiat = async (proof) => {
    try {
      setLoading(true);
      await tradeService.confirmFiatPayment(id, proof);
      toast.success('Fiat payment confirmed!');
      setStep('fiat_sent');
      fetchTrade();
    } catch (error) {
      toast.error('Failed to confirm fiat: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const handleSettleHTLC = async () => {
    try {
      setLoading(true);
      await tradeService.settleHTLC(id);
      toast.success('Trade settled! HTLC preimage revealed.');
      setStep('settled');
      fetchTrade();
    } catch (error) {
      toast.error('Failed to settle HTLC: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = async () => {
    if (!window.confirm('Are you sure you want to cancel this trade?')) return;
    
    try {
      setLoading(true);
      await tradeService.cancelTrade(id, currentUser.id);
      toast.success('Trade cancelled');
      fetchTrade();
    } catch (error) {
      toast.error('Failed to cancel trade: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  if (loading || !trade) {
    return <div className="trade-detail-container"><p>Loading trade...</p></div>;
  }

  const isBuyer = currentUser && trade.buyer_id === currentUser.id;
  const isSeller = currentUser && trade.seller_id === currentUser.id;

  return (
    <div className="trade-detail-container">
      <h1>Trade #{trade.id.substring(0, 8)}</h1>

      <div className="trade-overview">
        <div className="trade-card">
          <h2>Trade Details</h2>
          <p><strong>Status:</strong> <span className={`status-${trade.status}`}>{trade.status}</span></p>
          <p><strong>BTC Amount:</strong> {(trade.btc_amount_sat / 100_000_000).toFixed(8)} BTC</p>
          <p><strong>Fiat Amount:</strong> {trade.fiat_amount.toFixed(2)} {trade.fiat_currency}</p>
          <p><strong>Exchange Rate:</strong> {trade.rate.toFixed(2)} {trade.fiat_currency}/BTC</p>
          <p><strong>Payment Method:</strong> {trade.payment_method.replace('_', ' ')}</p>
        </div>

        <div className="participants-card">
          <h2>Participants</h2>
          {trade.buyer && (
            <div className="participant">
              <strong>Buyer:</strong> {trade.buyer.display_name}
              <br />
              <small>Trust: {trade.buyer.trust_level} | {trade.buyer.trade_count} trades</small>
            </div>
          )}
          {trade.seller && (
            <div className="participant">
              <strong>Seller:</strong> {trade.seller.display_name}
              <br />
              <small>Trust: {trade.seller.trust_level} | {trade.seller.trade_count} trades</small>
            </div>
          )}
        </div>
      </div>

      <div className="escrow-flow">
        <h2>Escrow Flow</h2>
        <div className="flow-steps">
          <div className={`step ${step === 'created' || step === 'matched' ? 'active' : 'done'}`}>
            <span className="step-num">1</span>
            <p>Match Initiated</p>
          </div>
          <div className={`step ${step === 'escrow_locked' ? 'active' : step === 'fiat_sent' || step === 'settled' ? 'done' : ''}`}>
            <span className="step-num">2</span>
            <p>HTLC Escrow</p>
          </div>
          <div className={`step ${step === 'fiat_sent' ? 'active' : step === 'settled' ? 'done' : ''}`}>
            <span className="step-num">3</span>
            <p>Fiat Confirmed</p>
          </div>
          <div className={`step ${step === 'settled' ? 'done' : ''}`}>
            <span className="step-num">4</span>
            <p>Settled</p>
          </div>
        </div>
      </div>

      {step === 'matched' && isBuyer && (
        <div className="action-section">
          <h2>Ready to Trade?</h2>
          <p>Click below to generate the Lightning invoice for the seller.</p>
          <button onClick={handleStartTrade} className="action-btn primary" disabled={loading}>
            {loading ? 'Starting...' : 'Start Trade & Generate Invoice'}
          </button>
        </div>
      )}

      {step === 'escrow_locked' && (
        <div className="action-section">
          <h2>Lightning Payment</h2>
          {invoice && (
            <PaymentModal
              invoice={invoice}
              amount={trade.btc_amount_sat}
              expiryTime={trade.htlc_expiry_time}
            />
          )}
          {isSeller && (
            <div className="seller-action">
              <h3>Waiting for Payment</h3>
              <p>Buyer is sending BTC via Lightning Network. This usually takes a few seconds.</p>
              {trade.htlc_expiry_time && (
                <p className="expiry">
                  Expires in: <Countdown date={new Date(trade.htlc_expiry_time)} />
                </p>
              )}
            </div>
          )}
          {isBuyer && (
            <div className="buyer-action">
              <h3>Send Payment</h3>
              <p>Use your Lightning wallet to send the invoice. Once sent, notify the seller to confirm fiat receipt.</p>
            </div>
          )}
        </div>
      )}

      {(step === 'fiat_sent' || step === 'settled') && (
        <div className="action-section">
          <h2>Trade Status</h2>
          {step === 'fiat_sent' && (
            <div>
              <p>Fiat payment confirmed! Settling HTLC...</p>
              {isSeller && (
                <button onClick={handleSettleHTLC} className="action-btn primary" disabled={loading}>
                  {loading ? 'Settling...' : 'Reveal Preimage & Settle'}
                </button>
              )}
            </div>
          )}
          {step === 'settled' && (
            <div className="success-message">
              <p>✓ Trade completed successfully!</p>
              <p>BTC transferred and payment received.</p>
            </div>
          )}
        </div>
      )}

      {trade.status === 'disputed' && (
        <div className="dispute-section">
          <h2>Trade Disputed</h2>
          <p>This trade is under dispute resolution. An automated system will review the evidence and resolve within 24 hours.</p>
        </div>
      )}

      {(step === 'matched' || step === 'escrow_locked') && (
        <div className="cancel-section">
          <button onClick={handleCancel} className="action-btn danger" disabled={loading}>
            Cancel Trade
          </button>
          <button onClick={() => setShowDisputeForm(true)} className="action-btn warning">
            Report Issue
          </button>
        </div>
      )}

      {showDisputeForm && (
        <DisputeForm
          tradeId={id}
          onClose={() => setShowDisputeForm(false)}
          onSubmit={fetchTrade}
        />
      )}
    </div>
  );
}

export default TradeDetail;
