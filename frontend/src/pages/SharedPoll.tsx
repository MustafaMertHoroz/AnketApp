import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { pollService, Poll } from '../services/api';
import PollItem from '../components/polls/PollItem';
import '../styles/SharedPoll.css';

const SharedPoll: React.FC = () => {
  const { shareLink } = useParams<{ shareLink: string }>();
  const navigate = useNavigate();
  const [poll, setPoll] = useState<Poll | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string>('');
  const currentUser = localStorage.getItem('username');

  useEffect(() => {
    if (shareLink) {
      loadPoll();
    }
  }, [shareLink]);

  const loadPoll = async () => {
    setLoading(true);
    setError('');
    try {
      const response = await pollService.getPollByShareLink(shareLink!, currentUser || undefined);
      setPoll(response);
    } catch (err) {
      console.error('Error loading poll:', err);
      setError('Anket bulunamadı veya erişim izniniz yok.');
    } finally {
      setLoading(false);
    }
  };

  const handleVote = () => {
    loadPoll();
  };

  if (loading) {
    return (
      <div className="shared-poll-container">
        <div className="loading-container">
          <div className="loading-spinner"></div>
          <p>Anket yükleniyor...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="shared-poll-container">
        <div className="error-container">
          <h2>Hata</h2>
          <p>{error}</p>
          <button onClick={() => navigate('/')} className="back-home-btn">
            Ana Sayfaya Dön
          </button>
        </div>
      </div>
    );
  }

  if (!poll) {
    return null;
  }

  return (
    <div className="shared-poll-container">
      <div className="shared-poll-header">
        <h1>Paylaşılan Anket</h1>
        {!currentUser && (
          <p className="login-prompt">
            Oy kullanmak için <a href="/login">giriş yapın</a>
          </p>
        )}
      </div>

      <div className="shared-poll-content">
        <PollItem 
          poll={poll} 
          currentUsername={currentUser || undefined} 
          onVote={handleVote} 
        />
      </div>

      <div className="shared-poll-footer">
        <button onClick={() => navigate('/')} className="back-home-btn">
          Ana Sayfaya Dön
        </button>
      </div>
    </div>
  );
};

export default SharedPoll;