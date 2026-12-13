package service

// contracts_service.go — M02.F01 委托合同服务（REQ-2026-044 批② ADR-0061：
// 自 business_plane_service.go 迁出 B3 保留面——business_plane 同时承载
// M06.F07 ReportNames，域摘面时合同服务必须留下）。
//
// contracts：tenant 收口；keyword LIKE contract_code/project_name；status 枚举
// active/archived（非法 400）；id 前缀 C-（uuid）；create 必填 6 键；
// update nil-skip（contractCode 不可变）；list 排序 updated_at desc, contract_code

import (
	"crypto/rand"
	"fmt"
	"strings"

	"gorm.io/gorm"

	familyerrors "lab-management-system-go/internal/impl/errors"
)

// ---- M02.F01 Contracts ----

// ContractStatuses 枚举（business 信封 enum_param! 同集）。
var ContractStatuses = []string{"active", "archived"}

// ContractService 合同面（tenant 收口）。
type ContractService struct {
	DB *gorm.DB
}

// NewContractService 构造。
func NewContractService(db *gorm.DB) *ContractService {
	return &ContractService{DB: db}
}

const contractsTable = "contracts"

// ValidContractStatus status 合法性（active/archived）。
func ValidContractStatus(status string) bool {
	for _, s := range ContractStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func dtoContract(row map[string]any) map[string]any {
	return map[string]any{
		"id": row["id"], "contractCode": row["contract_code"],
		"clientUnit": row["client_unit"], "projectName": row["project_name"],
		"projectLocation": row["project_location"], "constructionUnit": row["construction_unit"],
		"inspectionSpecialtyCode": row["inspection_specialty_code"],
		"buildingUnit":            row["building_unit"], "supervisorUnit": row["supervisor_unit"],
		"inspectionPerson": row["inspection_person"], "inspectionPhone": row["inspection_phone"],
		"witnessUnit": row["witness_unit"], "witness": row["witness"],
		"witnessPhone": row["witness_phone"], "contactPerson": row["contact_person"],
		"contactPhone": row["contact_phone"], "entrustedDate": row["entrusted_date"],
		"status": row["status"], "tenantId": row["tenant_id"],
		"createdAt": row["created_at"], "updatedAt": row["updated_at"],
	}
}

// findContract tenant+id 寻址（未知 → 404）。
func (s *ContractService) findContract(tenantID, id string) (map[string]any, error) {
	var rows []map[string]any
	if err := s.DB.Table(contractsTable).
		Where("tenant_id = ? AND id = ?", tenantID, id).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, familyerrors.ErrNotFound("Contract not found")
	}
	return rows[0], nil
}

// ListContracts keyword + status 过滤（信封在 handler——pageSize 缺省 20）。
func (s *ContractService) ListContracts(tenantID, keyword, status string) ([]map[string]any, error) {
	q := s.DB.Table(contractsTable).Where("tenant_id = ?", tenantID)
	if strings.TrimSpace(keyword) != "" {
		kw := "%" + strings.ToLower(keyword) + "%"
		q = q.Where("LOWER(contract_code) LIKE ? OR LOWER(project_name) LIKE ?", kw, kw)
	}
	if strings.TrimSpace(status) != "" {
		q = q.Where("status = ?", status)
	}
	var rows []map[string]any
	if err := q.Order("updated_at desc, contract_code asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, dtoContract(r))
	}
	return out, nil
}

// GetContract 详情。
func (s *ContractService) GetContract(tenantID, id string) (map[string]any, error) {
	row, err := s.findContract(tenantID, id)
	if err != nil {
		return nil, err
	}
	return dtoContract(row), nil
}

// CreateContractInput create 载荷（tenant 由 token claim 注入）。
type CreateContractInput struct {
	TenantID                string
	ContractCode            string
	ClientUnit, ProjectName string
	ProjectLocation         *string
	ConstructionUnit        string
	InspectionSpecialtyCode *string
	BuildingUnit            *string
	SupervisorUnit          *string
	InspectionPerson        *string
	InspectionPhone         *string
	WitnessUnit, Witness    string
	WitnessPhone            *string
	ContactPerson           *string
	ContactPhone            *string
	EntrustedDate           *string
	Status                  string
}

// CreateContract 新建（必填 6 键；status 非法 400；id C-<uuid>）。
func (s *ContractService) CreateContract(in CreateContractInput) (map[string]any, error) {
	if in.ContractCode == "" || in.ClientUnit == "" || in.ProjectName == "" ||
		in.ConstructionUnit == "" || in.WitnessUnit == "" || in.Witness == "" {
		return nil, familyerrors.ErrBadRequest(
			"contractCode/clientUnit/projectName/constructionUnit/witnessUnit/witness are required")
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	if !ValidContractStatus(status) {
		return nil, familyerrors.ErrBadRequest("unexpected status '" + status + "'")
	}
	id, err := newContractID()
	if err != nil {
		return nil, err
	}
	now := NowISO()
	row := map[string]any{
		"id": id, "contract_code": in.ContractCode,
		"client_unit": in.ClientUnit, "project_name": in.ProjectName,
		"project_location": in.ProjectLocation, "construction_unit": in.ConstructionUnit,
		"inspection_specialty_code": in.InspectionSpecialtyCode,
		"building_unit":             in.BuildingUnit, "supervisor_unit": in.SupervisorUnit,
		"inspection_person": in.InspectionPerson, "inspection_phone": in.InspectionPhone,
		"witness_unit": in.WitnessUnit, "witness": in.Witness,
		"witness_phone": in.WitnessPhone, "contact_person": in.ContactPerson,
		"contact_phone": in.ContactPhone, "entrusted_date": in.EntrustedDate,
		"status": status, "tenant_id": in.TenantID,
		"created_at": now, "updated_at": now,
	}
	if err := s.DB.Table(contractsTable).Create(row).Error; err != nil {
		return nil, err
	}
	return dtoContract(row), nil
}

// UpdateContract PATCH（nil 跳过；status 非法 400；contractCode 不可变）。
func (s *ContractService) UpdateContract(tenantID, id string,
	clientUnit, projectName string, projectLocation *string,
	constructionUnit string, inspectionSpecialtyCode *string,
	buildingUnit, supervisorUnit *string, inspectionPerson, inspectionPhone *string,
	witnessUnit, witness string, witnessPhone *string,
	contactPerson, contactPhone *string, entrustedDate *string, status string) (map[string]any, error) {
	if _, err := s.findContract(tenantID, id); err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": NowISO()}
	for col, v := range map[string]string{
		"client_unit": clientUnit, "project_name": projectName,
		"construction_unit": constructionUnit, "witness_unit": witnessUnit,
		"witness": witness,
	} {
		if v != "" {
			updates[col] = v
		}
	}
	for col, v := range map[string]*string{
		"project_location": projectLocation, "inspection_specialty_code": inspectionSpecialtyCode,
		"building_unit": buildingUnit, "supervisor_unit": supervisorUnit,
		"inspection_person": inspectionPerson, "inspection_phone": inspectionPhone,
		"witness_phone": witnessPhone, "contact_person": contactPerson,
		"contact_phone": contactPhone, "entrusted_date": entrustedDate,
	} {
		if v != nil {
			updates[col] = *v
		}
	}
	if status != "" {
		if !ValidContractStatus(status) {
			return nil, familyerrors.ErrBadRequest("unexpected status '" + status + "'")
		}
		updates["status"] = status
	}
	if err := s.DB.Table(contractsTable).
		Where("tenant_id = ? AND id = ?", tenantID, id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetContract(tenantID, id)
}

// DeleteContract 删除（未知 → 404；接样 FK RESTRICT 由 DB 拒）。
func (s *ContractService) DeleteContract(tenantID, id string) error {
	if _, err := s.findContract(tenantID, id); err != nil {
		return err
	}
	return s.DB.Table(contractsTable).
		Where("tenant_id = ? AND id = ?", tenantID, id).Delete(nil).Error
}

// newContractID C-<uuid v4>（rails SecureRandom.uuid 镜像）。
func newContractID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("C-%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
