import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import axios from 'axios';
import { API_BASE_URL } from '../config/api';
import '../styles/SerialPolls.css';

interface PollOption {
  id: number;
  text: string;
  vote_count: number;
}

interface Poll {
  id: number;
  question: string;
  options: PollOption[];
  total_votes: number;
  user_has_voted: boolean;
  user_vote_option_id?: number;
  user: {
    id: number;
    username: string;
    avatar_url?: string;
  };
  created_at: string;
}

const SerialPollsPage: React.FC = () => {
  const navigate = useNavigate();
  const [polls, setPolls] = useState<Poll[]>([]);
  const [currentPollIndex, setCurrentPollIndex] = useState(0);
  const [selectedOption, setSelectedOption] = useState<number | null>(null);
  const [hasVoted, setHasVoted] = useState(false);
  const [showResults, setShowResults] = useState(false);
  const [loading, setLoading] = useState(true);
  const [countdown, setCountdown] = useState<number | null>(null);

  const currentUser = JSON.parse(localStorage.getItem('user') || '{}');

  // Popüler anketleri getir
  const fetchPopularPolls = async () => {
    try {
      setLoading(true);
      const headers: any = {};
      if (currentUser.username) {
        headers['X-Username'] = currentUser.username;
      }

      const response = await axios.get(`${API_BASE_URL}/polls/popular?limit=20`, { headers });
      setPolls(response.data);
      setCurrentPollIndex(0);
      setSelectedOption(null);
      setHasVoted(false);
      setShowResults(false);
    } catch (error) {
      console.error('Error fetching popular polls:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPopularPolls();
  }, []);

  // Otomatik geçiş timer'ı
  useEffect(() => {
    if (showResults && countdown !== null) {
      if (countdown > 0) {
        const timer = setTimeout(() => {
          setCountdown(countdown - 1);
        }, 1000);
        return () => clearTimeout(timer);
      } else {
        // Süre doldu, sonraki ankete geç
        handleNextPoll();
      }
    }
  }, [countdown, showResults]);

  const handleVote = async () => {
    if (!selectedOption || !currentUser.username) return;

    const currentPoll = polls[currentPollIndex];
    
    try {
      await axios.post(
        `${API_BASE_URL}/polls/${currentPoll.id}/vote`,
        { option_id: selectedOption },
        { headers: { 'X-Username': currentUser.username } }
      );

      // Anket sonuçlarını güncelle
      const updatedPolls = [...polls];
      const votedOption = updatedPolls[currentPollIndex].options.find(opt => opt.id === selectedOption);
      if (votedOption) {
        votedOption.vote_count += 1;
        updatedPolls[currentPollIndex].total_votes += 1;
        updatedPolls[currentPollIndex].user_has_voted = true;
        updatedPolls[currentPollIndex].user_vote_option_id = selectedOption;
      }
      setPolls(updatedPolls);
      
      setHasVoted(true);
      setShowResults(true);
      setCountdown(5); // 5 saniye geri sayım başlat
    } catch (error) {
      console.error('Error voting:', error);
    }
  };

  const handleNextPoll = () => {
    if (currentPollIndex < polls.length - 1) {
      setCurrentPollIndex(currentPollIndex + 1);
      setSelectedOption(null);
      setHasVoted(false);
      setShowResults(false);
      setCountdown(null);
    } else {
      // Anketler bitti, yenilerini getir
      fetchPopularPolls();
    }
  };

  const handleSkip = () => {
    handleNextPoll();
  };

  if (loading) {
    return (
      <div className="serial-polls-container">
        <div className="loading-spinner">Yükleniyor...</div>
      </div>
    );
  }

  if (polls.length === 0) {
    return (
      <div className="serial-polls-container">
        <div className="no-polls">
          <h2>Anket Bulunamadı</h2>
          <p>Şu anda cevaplayabileceğiniz anket bulunmuyor.</p>
          <button onClick={() => navigate('/')} className="back-btn">
            Ana Sayfaya Dön
          </button>
        </div>
      </div>
    );
  }

  const currentPoll = polls[currentPollIndex];
  const totalVotes = showResults ? currentPoll.total_votes : 0;

  return (
    <div className="serial-polls-container">
      <div className="serial-poll-card">
        <div className="poll-header">
          <div className="poll-user-info">
            <img 
              src={currentPoll.user.avatar_url || '/default-avatar.png'} 
              alt={currentPoll.user.username}
              className="user-avatar"
            />
            <span className="username">@{currentPoll.user.username}</span>
          </div>
          <div className="poll-counter">
            {currentPollIndex + 1} / {polls.length}
          </div>
        </div>

        <div className="poll-content">
          <h2 className="poll-question">{currentPoll.question}</h2>
          
          <div className="poll-options">
            {currentPoll.options.map((option) => {
              const percentage = showResults && totalVotes > 0 
                ? Math.round((option.vote_count / totalVotes) * 100) 
                : 0;
              
              return (
                <div
                  key={option.id}
                  className={`poll-option ${selectedOption === option.id ? 'selected' : ''} ${showResults ? 'show-results' : ''}`}
                  onClick={() => !hasVoted && setSelectedOption(option.id)}
                >
                  {showResults && (
                    <div 
                      className="result-bar" 
                      style={{ width: `${percentage}%` }}
                    />
                  )}
                  <div className="option-content">
                    <span className="option-text">{option.text}</span>
                    {showResults && (
                      <span className="option-percentage">{percentage}%</span>
                    )}
                  </div>
                  {showResults && selectedOption === option.id && (
                    <span className="your-vote">✓</span>
                  )}
                </div>
              );
            })}
          </div>

          {showResults && countdown !== null && (
            <div className="countdown-timer">
              Sonraki ankete geçiliyor: {countdown}
            </div>
          )}
        </div>

        <div className="poll-actions">
          {!hasVoted ? (
            <>
              <button 
                className="vote-btn"
                onClick={handleVote}
                disabled={!selectedOption || !currentUser.username}
              >
                {currentUser.username ? 'Oy Ver' : 'Giriş Yapın'}
              </button>
              <button 
                className="skip-btn"
                onClick={handleSkip}
              >
                Atla →
              </button>
            </>
          ) : (
            <button 
              className="next-btn"
              onClick={handleNextPoll}
            >
              Sonraki Anket →
            </button>
          )}
        </div>
      </div>
    </div>
  );
};

export default SerialPollsPage;