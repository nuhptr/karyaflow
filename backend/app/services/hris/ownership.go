package hris

import "github.com/nuhptr/karyaflow/backend/app/services/shared"

/**
 * findOwnedByCompany loads an entity by ID, maps repository errors, and verifies its parent company ownership.
 */
func findOwnedByCompany[Entity any](
	ownerID, entityID int64,
	findEntity func(int64) (Entity, error),
	companyIDOf func(Entity) int64,
	companies *CompanyService,
) (Entity, error) {
	var emptyEntity Entity

	entity, queryError := findEntity(entityID)
	if queryError != nil {
		return emptyEntity, shared.MapRepositoryError(queryError)
	}

	if ownershipError := companies.VerifyOwnership(ownerID, companyIDOf(entity)); ownershipError != nil {
		return emptyEntity, ownershipError
	}

	return entity, nil
}
