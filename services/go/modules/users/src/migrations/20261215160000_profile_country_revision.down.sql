DROP TRIGGER profiles_country_revision ON profiles;
DROP FUNCTION maintain_profile_country_revision();
ALTER TABLE profiles DROP COLUMN country_revision;
