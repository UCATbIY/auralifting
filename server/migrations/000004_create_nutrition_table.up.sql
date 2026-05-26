CREATE TABLE nutrition (
   id BIGSERIAL PRIMARY KEY,
   user_id BIGINT REFERENCES users (id),
   kcal INT NOT NULL,
   protein INT NOT NULL,
   fats INT NOT NULL,
   carbs INT NOT NULL,
   date TIMESTAMPTZ DEFAULT NOW()
);
