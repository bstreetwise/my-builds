import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { userService } from '../services/api';
import { toast } from 'react-toastify';
import '../styles/UserProfile.css';

function UserProfile({ currentUser }) {
  const { id } = useParams();
  const [user, setUser] = useState(null);
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchUserData();
  }, [id]);

  const fetchUserData = async () => {
    setLoading(true);
    try {
      const userRes = await userService.getUser(id);
      const statsRes = await userService.getUserStats(id);
      setUser(userRes.data);
      setStats(statsRes.data);
    } catch (error) {
      toast.error('Failed to fetch user profile');
    } finally {
      setLoading(false);
    }
  };

  if (loading || !user) {
    return <div className="profile-container"><p>Loading profile...</p></div>;
  }

  const getTrustLevelColor = (level) => {
    const colors = {
      'bronze': '#CD7F32',
      'silver': '#C0C0C0',
      'gold': '#FFD700',
    };
    return colors[level] || '#95a5a6';
  };

  return (
    <div className="profile-container">
      <div className="profile-header">
        {user.profile_pic_url && (
          <img src={user.profile_pic_url} alt={user.display_name} className="profile-pic" />
        )}
        <div className="profile-info">
          <h1>{user.display_name}</h1>
          <p className="telegram-id">@{user.telegram_id}</p>
          <div className="trust-badge" style={{ backgroundColor: getTrustLevelColor(user.trust_level) }}>
            {user.trust_level.toUpperCase()}
          </div>
        </div>
      </div>

      {stats && (
        <div className="stats-grid">
          <div className="stat-card">
            <h3>Total Trades</h3>
            <p className="stat-value">{stats.total_trades}</p>
          </div>
          <div className="stat-card">
            <h3>Success Rate</h3>
            <p className="stat-value">{(user.success_rate * 100).toFixed(1)}%</p>
          </div>
          <div className="stat-card">
            <h3>Disputes</h3>
            <p className="stat-value">{stats.disputed_trades}</p>
          </div>
          <div className="stat-card">
            <h3>Member Since</h3>
            <p className="stat-value">{new Date(stats.member_since).toLocaleDateString()}</p>
          </div>
        </div>
      )}

      <div className="profile-details">
        <h2>Details</h2>
        <div className="detail-row">
          <strong>Active:</strong>
          <span>{user.is_active ? '✓ Yes' : '✗ No'}</span>
        </div>
        <div className="detail-row">
          <strong>Last Active:</strong>
          <span>{new Date(user.last_active_time).toLocaleString()}</span>
        </div>
        {user.preferred_zone && (
          <div className="detail-row">
            <strong>Preferred Zone:</strong>
            <span>{user.preferred_zone}</span>
          </div>
        )}
      </div>

      {stats && (
        <div className="trade-stats">
          <h2>Trade Statistics</h2>
          <div className="stats-bars">
            <div className="stat-bar">
              <span>Settled</span>
              <div className="bar">
                <div
                  className="filled"
                  style={{
                    width: `${(stats.settled_trades / stats.total_trades) * 100 || 0}%`,
                    backgroundColor: '#27ae60',
                  }}
                ></div>
              </div>
              <span>{stats.settled_trades}</span>
            </div>
            <div className="stat-bar">
              <span>Disputed</span>
              <div className="bar">
                <div
                  className="filled"
                  style={{
                    width: `${(stats.disputed_trades / stats.total_trades) * 100 || 0}%`,
                    backgroundColor: '#c0392b',
                  }}
                ></div>
              </div>
              <span>{stats.disputed_trades}</span>
            </div>
            <div className="stat-bar">
              <span>Open</span>
              <div className="bar">
                <div
                  className="filled"
                  style={{
                    width: `${(stats.open_trades / stats.total_trades) * 100 || 0}%`,
                    backgroundColor: '#f39c12',
                  }}
                ></div>
              </div>
              <span>{stats.open_trades}</span>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default UserProfile;
