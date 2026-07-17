package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func writeHandlerAudit(ctx context.Context, repos *repository.Repositories, tenantID uuid.UUID, actorID string, action, resourceType string, resourceID uuid.UUID, before, after, metadata map[string]any) {
	if repos == nil || repos.Audits == nil || tenantID == uuid.Nil || resourceID == uuid.Nil {
		return
	}
	actorUUID, err := uuid.Parse(actorID)
	if err != nil {
		actorUUID = uuid.Nil
	}
	_ = repos.Audits.Write(ctx, tenantID, actorUUID, action, resourceType, resourceID, before, after, metadata)
}

func uuidStringValue(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func vehicleAuditMap(v *repository.Vehicle) map[string]any {
	if v == nil {
		return nil
	}
	return map[string]any{
		"id":               v.ID.String(),
		"plate":            v.Plate,
		"code":             v.Code,
		"name":             v.Name,
		"model":            v.Model,
		"vin":              v.VIN,
		"brand":            v.Brand,
		"color":            v.Color,
		"status":           v.Status,
		"lifecycle_status": v.LifecycleStatus,
		"fleet_id":         uuidStringValue(v.FleetID),
		"device_id":        uuidStringValue(v.DeviceID),
	}
}

func fleetAuditMap(f *repository.Fleet) map[string]any {
	if f == nil {
		return nil
	}
	return map[string]any{
		"id":          f.ID.String(),
		"name":        f.Name,
		"description": f.Description,
		"code":        f.Code,
		"path":        f.Path,
	}
}

func organizationAuditMap(org *repository.Organization) map[string]any {
	if org == nil {
		return nil
	}
	return map[string]any{
		"id":        org.ID.String(),
		"parent_id": uuidStringValue(org.ParentID),
		"name":      org.Name,
		"code":      org.Code,
		"type":      org.Type,
		"status":    org.Status,
		"path":      org.Path,
	}
}

func deviceAuditMap(dev *repository.Device) map[string]any {
	if dev == nil {
		return nil
	}
	return map[string]any{
		"id":               dev.ID.String(),
		"name":             dev.Name,
		"model_code":       dev.ModelCode,
		"serial_no":        dev.SerialNo,
		"protocol":         firstNonEmpty(dev.ProtocolHint, dev.Protocol),
		"status":           dev.Status,
		"lifecycle_status": dev.LifecycleStatus,
		"imei":             dev.IMEI,
		"phone":            dev.Phone,
	}
}

func deviceIdentityAuditMap(identity *repository.DeviceIdentity) map[string]any {
	if identity == nil {
		return nil
	}
	return map[string]any{
		"id":               identity.ID.String(),
		"device_id":        identity.DeviceID.String(),
		"protocol":         identity.Protocol,
		"identity_type":    identity.IdentityType,
		"raw_value":        identity.RawValue,
		"normalized_value": identity.NormalizedValue,
		"status":           identity.Status,
	}
}

func deviceComponentAuditMap(component *repository.DeviceComponent) map[string]any {
	if component == nil {
		return nil
	}
	return map[string]any{
		"id":             component.ID.String(),
		"device_id":      component.DeviceID.String(),
		"component_type": component.ComponentType,
		"channel_no":     component.ChannelNo,
		"name":           component.Name,
		"semantic_type":  component.SemanticType,
		"bus_type":       component.BusType,
		"direction":      component.Direction,
		"unit":           component.Unit,
		"status":         component.Status,
	}
}

func unknownDeviceAuditMap(device *repository.UnknownDevice) map[string]any {
	if device == nil {
		return nil
	}
	return map[string]any{
		"id":               device.ID.String(),
		"protocol":         device.Protocol,
		"identity_type":    device.IdentityType,
		"raw_value":        device.RawValue,
		"normalized_value": device.NormalizedValue,
		"status":           device.Status,
		"seen_count":       device.SeenCount,
	}
}
