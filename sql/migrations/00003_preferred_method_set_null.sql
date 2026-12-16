-- +goose Up
ALTER TABLE payments.billing_profiles
DROP CONSTRAINT billing_profiles_preferred_method_fk;

ALTER TABLE payments.billing_profiles
ADD CONSTRAINT billing_profiles_preferred_method_fk FOREIGN KEY (preferred_payment_method_id, id) REFERENCES payments.payment_methods (id, billing_profile_id) ON DELETE SET NULL (preferred_payment_method_id) DEFERRABLE INITIALLY DEFERRED;

-- +goose Down
ALTER TABLE payments.billing_profiles
DROP CONSTRAINT billing_profiles_preferred_method_fk;

ALTER TABLE payments.billing_profiles
ADD CONSTRAINT billing_profiles_preferred_method_fk FOREIGN KEY (preferred_payment_method_id, id) REFERENCES payments.payment_methods (id, billing_profile_id) ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;
