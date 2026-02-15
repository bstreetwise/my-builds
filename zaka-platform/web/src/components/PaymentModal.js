import React, { useState, useRef } from 'react';
import QRCode from 'qrcode.react';
import '../styles/PaymentModal.css';

function PaymentModal({ invoice, amount, expiryTime }) {
  const [copied, setCopied] = useState(false);
  const qrRef = useRef();

  const handleCopyInvoice = () => {
    navigator.clipboard.writeText(invoice);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleDownloadQR = () => {
    const canvas = qrRef.current.querySelector('canvas');
    const link = document.createElement('a');
    link.download = 'lightning-invoice.png';
    link.href = canvas.toDataURL();
    link.click();
  };

  return (
    <div className="payment-modal">
      <div className="modal-content">
        <h3>Lightning Invoice</h3>
        
        <div className="qr-section" ref={qrRef}>
          <QRCode
            value={invoice}
            size={256}
            level="H"
            includeMargin={true}
          />
        </div>

        <div className="invoice-info">
          <p><strong>Amount:</strong> {(amount / 100_000_000).toFixed(8)} BTC ({amount} sats)</p>
          {expiryTime && (
            <p><strong>Expires:</strong> {new Date(expiryTime).toLocaleString()}</p>
          )}
        </div>

        <div className="invoice-text">
          <label>Invoice (click to copy):</label>
          <textarea
            value={invoice}
            readOnly
            onClick={handleCopyInvoice}
            rows="4"
          />
          <button onClick={handleCopyInvoice} className="copy-btn">
            {copied ? 'Copied!' : 'Copy Invoice'}
          </button>
        </div>

        <button onClick={handleDownloadQR} className="download-btn">
          Download QR Code
        </button>

        <div className="instructions">
          <h4>How to pay:</h4>
          <ol>
            <li>Open your Lightning wallet (Breez, Phoenix, etc.)</li>
            <li>Scan the QR code or paste the invoice</li>
            <li>Confirm the payment</li>
            <li>Seller will receive payment notification within seconds</li>
          </ol>
        </div>
      </div>
    </div>
  );
}

export default PaymentModal;
