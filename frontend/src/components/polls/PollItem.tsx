import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import { Poll, pollService } from '../../services/api';
import Comments from '../comments/Comments';
import { getImageUrl } from '../../utils/imageUrl';
import './PollItem.css';

interface PollItemProps {
  poll: Poll;
  currentUsername?: string;
  onVote: () => void;
}

const PollItem: React.FC<PollItemProps> = ({ poll, currentUsername, onVote }) => {
  const [voting, setVoting] = useState(false);
  const [selectedOption, setSelectedOption] = useState<number | null>(null);
  const [showFilters, setShowFilters] = useState(false);
  const [activeFilter, setActiveFilter] = useState<{gender?: string, ageRange?: string}>({});
  const [filteredPoll, setFilteredPoll] = useState<Poll | null>(null);
  const [showImageModal, setShowImageModal] = useState(false);
  const [showShareModal, setShowShareModal] = useState(false);
  const [showChart, setShowChart] = useState(false);
  const [showComments, setShowComments] = useState(false);

  const handleVote = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    
    if (!currentUsername || !selectedOption) return;

    setVoting(true);
    try {
      await pollService.votePoll(poll.id, selectedOption, currentUsername);
      onVote();
    } catch (err: any) {
      console.error('Oylama hatası:', err);
      alert(err.response?.data?.error || 'Oy verilemedi');
    } finally {
      setVoting(false);
    }
  };

  const handleFilterChange = async (newFilter: {gender?: string, ageRange?: string}) => {
    setActiveFilter(newFilter);
    
    if (!newFilter.gender && !newFilter.ageRange) {
      setFilteredPoll(null);
      return;
    }

    try {
      let ageMin, ageMax;
      if (newFilter.ageRange) {
        const [min, max] = newFilter.ageRange.split('-');
        ageMin = parseInt(min);
        ageMax = max === '+' ? undefined : parseInt(max);
      }

      const filtered = await pollService.getPollByDemographic(
        poll.id, 
        newFilter.gender,
        ageMin,
        ageMax
      );
      setFilteredPoll(filtered);
    } catch (err) {
      console.error('Filtre hatası:', err);
    }
  };

  const handleCopyShareLink = () => {
    if (poll.share_link) {
      const shareUrl = `${window.location.origin}/poll/share/${poll.share_link}`;
      navigator.clipboard.writeText(shareUrl).then(() => {
        alert('Anket linki kopyalandı!');
      }).catch(() => {
        alert('Link kopyalanamadı!');
      });
    }
  };

  const displayPoll = filteredPoll || poll;
  const totalVotes = displayPoll.options.reduce((sum, opt) => sum + opt.vote_count, 0);
  
  // Find the highest percentage option
  const maxPercentage = Math.max(...displayPoll.options.map(opt => opt.percentage));

  return (
    <div className="poll-item">
      <div className="poll-header">
        <Link to={`/profile/${poll.username}`} className="poll-user-info">
          {poll.user_avatar ? (
            <img 
              src={poll.user_avatar.startsWith('http') ? poll.user_avatar : `http://localhost:8080${encodeURI(poll.user_avatar)}`} 
              alt={poll.username} 
              className="poll-avatar-img" 
            />
          ) : (
            <span className="poll-avatar">👤</span>
          )}
          <span className="poll-username">@{poll.username}</span>
        </Link>
        <button 
          className="chart-icon-btn"
          onClick={() => setShowChart(!showChart)}
          title={showChart ? "Ankete dön" : "Grafiği göster"}
        >
          {showChart ? "📋" : "📊"}
        </button>
      </div>

      <div className="poll-question">{poll.question}</div>

      {poll.image_url && (
        <>
          <div className="poll-image-container" onClick={() => setShowImageModal(true)}>
            <img 
              src={getImageUrl(poll.image_url)} 
              alt="Poll" 
              className="poll-image" 
            />
          </div>
          
          {showImageModal && (
            <div className="image-modal" onClick={() => setShowImageModal(false)}>
              <button className="image-modal-close" onClick={() => setShowImageModal(false)}>×</button>
              <img 
                src={getImageUrl(poll.image_url)} 
                alt="Poll" 
                className="image-modal-content"
                onClick={(e) => e.stopPropagation()}
              />
            </div>
          )}
        </>
      )}

      {!showChart ? (
        <div className="poll-options">
          {displayPoll.options.map((option) => (
            <div key={option.id} className="poll-option">
              {!poll.user_voted && currentUsername ? (
                <label className="option-label">
                  <input
                    type="radio"
                    name={`poll-${poll.id}`}
                    value={option.id}
                    checked={selectedOption === option.id}
                    onChange={() => setSelectedOption(option.id)}
                    disabled={voting}
                  />
                  <span className="option-text">{option.text}</span>
                </label>
              ) : (
                <div className="option-result">
                  <div className="option-info">
                    <span className="option-text">{option.text}</span>
                    <span className="option-votes">
                      {option.vote_count} oy ({option.percentage.toFixed(1)}%)
                    </span>
                  </div>
                  <div className="option-bar">
                    <div 
                      className={`option-fill ${option.user_voted ? 'user-voted' : ''} ${
                        option.percentage === maxPercentage ? 'highest' : 'not-highest'
                      }`}
                      style={{ width: `${option.percentage}%` }}
                    />
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      ) : (
        <div className="chart-view">
          <div className="vertical-bar-chart">
            <div className="chart-bars">
              {displayPoll.options.map((option) => (
                <div key={option.id} className="chart-column">
                  <div className="bar-container">
                    <span className="bar-percentage">{option.percentage.toFixed(1)}%</span>
                    <div 
                      className={`vertical-bar ${option.percentage === maxPercentage ? 'highest' : 'not-highest'}`}
                      style={{ height: `${option.percentage * 2}px` }}
                    />
                  </div>
                  <div className="bar-label">{option.text}</div>
                  <div className="bar-votes">{option.vote_count} oy</div>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}

      {!poll.user_voted && currentUsername && (
        <button
          className="vote-button"
          onClick={handleVote}
          disabled={!selectedOption || voting}
        >
          {voting ? 'Oy veriliyor...' : 'Oy Ver'}
        </button>
      )}

      {poll.user_voted && (
        <div className="voted-info">
          ✓ Oy kullandınız
        </div>
      )}

      <div className="poll-stats">
        <span>Toplam {totalVotes} oy</span>
        {poll.is_private && poll.share_link && (
          <button 
            className="share-poll-btn"
            onClick={handleCopyShareLink}
            title="Anket linkini kopyala"
          >
            🔗 Paylaş
          </button>
        )}
        {poll.user_voted && (
          <button 
            className="filter-toggle-btn"
            onClick={() => setShowFilters(!showFilters)}
          >
            {showFilters ? 'Filtreleri Gizle' : 'Demografik Filtreler'}
          </button>
        )}
        <button 
          className="comment-toggle-btn"
          onClick={() => setShowComments(!showComments)}
        >
          💬 {showComments ? 'Yorumları Gizle' : 'Yorumlar'}
        </button>
      </div>

      {showFilters && poll.user_voted && (
        <div className="demographic-filters">
          <div className="filter-section">
            <span className="filter-label">Cinsiyet:</span>
            <div className="filter-buttons">
              <button 
                className={`filter-btn ${!activeFilter.gender ? 'active' : ''}`}
                onClick={() => handleFilterChange({})}
              >
                Tümü
              </button>
              <button 
                className={`filter-btn ${activeFilter.gender === 'male' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: 'male'})}
              >
                Erkek
              </button>
              <button 
                className={`filter-btn ${activeFilter.gender === 'female' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: 'female'})}
              >
                Kadın
              </button>
            </div>
          </div>
          <div className="filter-section">
            <span className="filter-label">Yaş Aralığı:</span>
            <div className="filter-buttons">
              <button 
                className={`filter-btn ${!activeFilter.ageRange ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender})}
              >
                Tümü
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '10-18' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '10-18'})}
              >
                10-18
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '19-25' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '19-25'})}
              >
                19-25
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '26-35' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '26-35'})}
              >
                26-35
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '36-45' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '36-45'})}
              >
                36-45
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '46-60' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '46-60'})}
              >
                46-60
              </button>
              <button 
                className={`filter-btn ${activeFilter.ageRange === '60+' ? 'active' : ''}`}
                onClick={() => handleFilterChange({gender: activeFilter.gender, ageRange: '60+'})}
              >
                60+
              </button>
            </div>
          </div>
        </div>
      )}
      
      {showComments && (
        <Comments 
          type="poll" 
          itemId={poll.id} 
          currentUsername={currentUsername}
        />
      )}

    </div>
  );
};

export default PollItem;