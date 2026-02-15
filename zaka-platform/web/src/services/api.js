import axios from 'axios';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// User endpoints
export const userService = {
  getOrCreateUser: (telegramId, displayName) =>
    api.post('/users', { telegram_id: telegramId, display_name: displayName }),
  
  getUser: (userId) =>
    api.get(`/users/${userId}`),
  
  updateProfile: (userId, updates) =>
    api.put(`/users/${userId}/profile`, updates),
  
  getReputation: (userId) =>
    api.get(`/users/${userId}/reputation`),
  
  searchUsers: (query) =>
    api.get('/users/search', { params: { q: query } }),
  
  getTopTraders: () =>
    api.get('/users/top-traders'),
  
  getUserStats: (userId) =>
    api.get(`/users/${userId}/stats`),
};

// Trade endpoints
export const tradeService = {
  listOpenOrders: (paymentMethod = '', currency = '') =>
    api.get('/trades', { params: { payment_method: paymentMethod, currency } }),
  
  createTrade: (tradeData) =>
    api.post('/trades', tradeData),
  
  getTrade: (tradeId) =>
    api.get(`/trades/${tradeId}`),
  
  matchTrade: (tradeId, counterpartyId) =>
    api.post(`/trades/${tradeId}/match`, { counterparty_id: counterpartyId }),
  
  startTrade: (tradeId) =>
    api.post(`/trades/${tradeId}/start`),
  
  confirmFiatPayment: (tradeId, confirmationProof) =>
    api.post(`/trades/${tradeId}/confirm-fiat`, { confirmation_proof: confirmationProof }),
  
  settleHTLC: (tradeId) =>
    api.post(`/trades/${tradeId}/settle`),
  
  cancelTrade: (tradeId, initiatorId) =>
    api.post(`/trades/${tradeId}/cancel`, { initiator_id: initiatorId }),
  
  getUserTrades: (userId, status = '') =>
    api.get(`/trades/user/${userId}`, { params: { status } }),
  
  getMarketStats: () =>
    api.get('/market/stats'),
};

// Escrow/HTLC endpoints
export const escrowService = {
  createEscrow: (tradeId) =>
    api.post(`/escrow/${tradeId}/create`),
  
  getInvoice: (tradeId) =>
    api.get(`/escrow/${tradeId}/invoice`),
  
  checkHTLCStatus: (tradeId) =>
    api.get(`/escrow/${tradeId}/status`),
};

// Payment endpoints
export const paymentService = {
  verifyFiatPayment: (phoneNumber, amount, reference) =>
    api.post('/payments/verify', { phone_number: phoneNumber, amount, reference }),
  
  checkPaymentStatus: (reference) =>
    api.get('/payments/ecocash/status', { params: { reference } }),
};

// Dispute endpoints
export const disputeService = {
  createDispute: (tradeId, initiatorId, category, description, evidence) =>
    api.post('/disputes', {
      trade_id: tradeId,
      initiator_id: initiatorId,
      category,
      description,
      evidence,
    }),
  
  getDispute: (disputeId) =>
    api.get(`/disputes/${disputeId}`),
  
  resolveDispute: (disputeId, resolution) =>
    api.post(`/disputes/${disputeId}/resolve`, resolution),
};

export default api;
