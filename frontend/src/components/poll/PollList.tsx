import React from 'react';
import PollItem from '../polls/PollItem';
import { Poll } from '../../services/api';

interface PollListProps {
  polls: Poll[];
  onPollUpdate?: () => void;
}

const PollList: React.FC<PollListProps> = ({ polls, onPollUpdate }) => {
  if (polls.length === 0) {
    return (
      <div className="no-polls" style={{ textAlign: 'center', padding: '40px', color: '#536471' }}>
        <p>Henüz hiç anket yok.</p>
      </div>
    );
  }

  return (
    <div className="poll-list">
      {polls.map((poll) => (
        <PollItem
          key={poll.id}
          poll={poll}
          onVote={onPollUpdate || (() => {})}
        />
      ))}
    </div>
  );
};

export default PollList;