// frontend/src/Board.tsx
import React from 'react';

interface BoardProps {
  board: number[]; // Array of 9 numbers: 0=Empty, 1=X, 2=O
  onMove: (index: number) => void;
  disabled: boolean;
}

const Board: React.FC<BoardProps> = ({ board, onMove, disabled }) => {
  return (
    <div className={`tic-tac-toe-board ${disabled ? 'disabled' : ''}`}>
      {board.map((cell, index) => (
        <button
          key={index}
          className={`cell ${cell === 1 ? 'X' : cell === 2 ? 'O' : ''}`}
          onClick={() => cell === 0 && !disabled && onMove(index)}
          disabled={disabled || cell !== 0}
        >
          {cell === 1 ? 'X' : cell === 2 ? 'O' : ''}
        </button>
      ))}
    </div>
  );
};

export default Board;
