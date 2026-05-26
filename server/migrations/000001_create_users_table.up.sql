CREATE TABLE users (
   id BIGSERIAL PRIMARY KEY,
   sso_user_id BIGINT UNIQUE NOT NULL,
   username TEXT NOT NULL,
   city TEXT NOT NULL,
   gym TEXT NOT NULL,
   days_a_week INTEGER NOT NULL CHECK (days_a_week BETWEEN 1 AND 7),
   experience INTEGER NOT NULL, -- in months
   goal TEXT CHECK (goal IN ('mass', 'cut', 'maintain')) NOT NULL,
   weight INTEGER NOT NULL,
   height INTEGER NOT NULL,
   constraints TEXT[] NOT NULL, -- ['back', 'knees', 'shoulders']
   sex TEXT CHECK (goal IN ('female', 'male')) NOT NULL,
   age INTEGER CHECK (age BETWEEN 14 AND 99) NOT NULL,
   activity_level INTEGER CHECK (activity_level BETWEEN 1 AND 10) NOT NULL,
   contact TEXT NOT NULL,
   avatar_url TEXT,
   created_at TIMESTAMPTZ DEFAULT NOW(),
   updated_at TIMESTAMPTZ DEFAULT NOW()
);
