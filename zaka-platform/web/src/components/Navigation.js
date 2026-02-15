import React from 'react';
import { Link } from 'react-router-dom';
import './Navigation.css';

function Navigation({ currentUser, onLogout }) {
  return (
    <nav className="navbar">
      <div className="nav-container">
        <Link to="/" className="logo">
          ⚡ Zimbabwe Escrow
        </Link>
        
        <div className="nav-menu">
          <Link to="/orders" className="nav-link">
            Browse Orders
          </Link>
          
          {currentUser ? (
            <>
              <Link to="/my-trades" className="nav-link">
                My Trades
              </Link>
              <Link to="/create-order" className="nav-link nav-button">
                Create Order
              </Link>
              <div className="user-menu">
                <Link to={`/profile/${currentUser.id}`} className="nav-link">
                  {currentUser.display_name}
                </Link>
                <button onClick={onLogout} className="logout-btn">
                  Logout
                </button>
              </div>
            </>
          ) : (
            <Link to="/" className="nav-link nav-button">
              Login
            </Link>
          )}
        </div>
      </div>
    </nav>
  );
}

export default Navigation;
