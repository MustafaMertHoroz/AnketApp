import React from 'react';
import { Poll } from '../../services/api';
import PollItem from './PollItem';

interface PollListProps {
  polls: Poll[];
  currentUsername?: string;
  onVote: () => void;
}

const PollList: React.FC<PollListProps> = ({ polls, currentUsername, onVote }) => {
  if (polls.length === 0) {
    return null;
  }

  return (
    <div className="poll-list">
      {polls.map((poll) => (
        <PollItem
          key={poll.id}
          poll={poll}
          currentUsername={currentUsername}
          onVote={onVote}
        />
      ))}
    </div>
  );
};

export default PollList;