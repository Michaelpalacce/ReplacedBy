CREATE TABLE IF NOT EXISTS sectors (
    id INT AUTO_INCREMENT PRIMARY KEY,
    slug VARCHAR(100) NOT NULL UNIQUE, -- e.g., 'technology', for urls
    name VARCHAR(100) NOT NULL,        -- e.g., 'Technology', for humanz
    hit_counter BIGINT UNSIGNED NOT NULL DEFAULT 0
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS jobs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    sector_id INT NOT NULL, -- `tis the FOREIGN key
    slug VARCHAR(100) NOT NULL UNIQUE, -- e.g., 'software-engineer', for urls
    title VARCHAR(100) NOT NULL,       -- e.g., 'Software Engineer', for humanz
    hit_counter BIGINT UNSIGNED NOT NULL DEFAULT 0,
    CONSTRAINT fk_job_sector 
        FOREIGN KEY (sector_id) 
        REFERENCES sectors(id) 
        ON DELETE CASCADE
) ENGINE=InnoDB;

-- Data Down from this was AI generated... I ain't typing this by hand. AI hallucinated some jobs. Some of these probably have no way of
-- getting replaced, but oh well :)
-- --------------------------------------------------------
-- 1. SECTORS
-- --------------------------------------------------------
INSERT INTO sectors (slug, name) VALUES ('technology', 'Technology & IT');
INSERT INTO sectors (slug, name) VALUES ('healthcare', 'Healthcare & Medicine');
INSERT INTO sectors (slug, name) VALUES ('finance-legal', 'Finance & Legal');
INSERT INTO sectors (slug, name) VALUES ('construction-trades', 'Construction & Skilled Trades');
INSERT INTO sectors (slug, name) VALUES ('retail-sales', 'Retail & Sales');
INSERT INTO sectors (slug, name) VALUES ('education', 'Education & Academia');
INSERT INTO sectors (slug, name) VALUES ('hospitality-food', 'Hospitality, Food & Tourism');
INSERT INTO sectors (slug, name) VALUES ('transportation-logistics', 'Transportation & Logistics');
INSERT INTO sectors (slug, name) VALUES ('creative-media', 'Arts, Design & Media');
INSERT INTO sectors (slug, name) VALUES ('manufacturing-engineering', 'Manufacturing & Engineering');
INSERT INTO sectors (slug, name) VALUES ('admin-hr', 'Administration & Human Resources');
INSERT INTO sectors (slug, name) VALUES ('public-service', 'Public Service & Safety');

-- --------------------------------------------------------
-- 2. TECHNOLOGY & IT
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'software-engineer', 'Software Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'data-scientist', 'Data Scientist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'product-manager', 'Product Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'system-administrator', 'System Administrator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'ui-ux-designer', 'UI/UX Designer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'qa-engineer', 'QA Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'frontend-developer', 'Frontend Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'backend-developer', 'Backend Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'full-stack-developer', 'Full Stack Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'devops-engineer', 'DevOps Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'cybersecurity-analyst', 'Cybersecurity Analyst');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'game-developer', 'Game Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'mobile-app-developer', 'Mobile App Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'cloud-architect', 'Cloud Architect');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'database-administrator', 'Database Administrator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'ai-engineer', 'AI / ML Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'it-support-specialist', 'IT Support Specialist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'network-engineer', 'Network Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'blockchain-developer', 'Blockchain Developer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'technology'), 'scrum-master', 'Scrum Master');

-- --------------------------------------------------------
-- 3. HEALTHCARE & MEDICINE
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'registered-nurse', 'Registered Nurse');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'physician', 'Physician / Doctor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'pharmacist', 'Pharmacist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'surgeon', 'Surgeon');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'anesthesiologist', 'Anesthesiologist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'pediatrician', 'Pediatrician');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'psychiatrist', 'Psychiatrist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'veterinarian', 'Veterinarian');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'physical-therapist', 'Physical Therapist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'radiologic-technologist', 'Radiologic Technologist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'dietitian', 'Dietitian / Nutritionist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'phlebotomist', 'Phlebotomist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'dentist', 'Dentist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'occupational-therapist', 'Occupational Therapist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'medical-assistant', 'Medical Assistant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'healthcare'), 'chiropractor', 'Chiropractor');

-- --------------------------------------------------------
-- 4. FINANCE & LEGAL
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'accountant', 'Accountant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'financial-analyst', 'Financial Analyst');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'lawyer', 'Lawyer / Attorney');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'paralegal', 'Paralegal');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'auditor', 'Auditor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'investment-banker', 'Investment Banker');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'actuary', 'Actuary');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'compliance-officer', 'Compliance Officer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'tax-specialist', 'Tax Specialist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'loan-officer', 'Loan Officer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'real-estate-agent', 'Real Estate Agent');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'stock-broker', 'Stock Broker');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'finance-legal'), 'bookkeeper', 'Bookkeeper');

-- --------------------------------------------------------
-- 5. CONSTRUCTION & SKILLED TRADES
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'electrician', 'Electrician');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'plumber', 'Plumber');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'carpenter', 'Carpenter');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'welder', 'Welder');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'hvac-technician', 'HVAC Technician');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'roofer', 'Roofer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'mason', 'Mason / Bricklayer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'painter', 'Painter');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'landscaper', 'Landscaper');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'heavy-equipment-operator', 'Heavy Equipment Operator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'crane-operator', 'Crane Operator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'locksmith', 'Locksmith');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'glazier', 'Glazier');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'construction-trades'), 'pest-control-technician', 'Pest Control Technician');

-- --------------------------------------------------------
-- 6. RETAIL & SALES
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'cashier', 'Cashier');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'sales-associate', 'Sales Associate');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'store-manager', 'Store Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'customer-service-rep', 'Customer Service Representative');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'inventory-specialist', 'Inventory Specialist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'visual-merchandiser', 'Visual Merchandiser');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'retail-buyer', 'Retail Buyer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'account-executive', 'Account Executive');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'brand-ambassador', 'Brand Ambassador');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'telesales-agent', 'Telesales Agent');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'retail-sales'), 'personal-shopper', 'Personal Shopper');

-- --------------------------------------------------------
-- 7. EDUCATION & ACADEMIA
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'teacher', 'Teacher');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'professor', 'Professor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'tutor', 'Tutor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'special-education-teacher', 'Special Education Teacher');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'school-principal', 'School Principal');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'librarian', 'Librarian');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'guidance-counselor', 'Guidance Counselor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'research-assistant', 'Research Assistant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'education'), 'esl-teacher', 'ESL Teacher');

-- --------------------------------------------------------
-- 8. HOSPITALITY, FOOD & TOURISM
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'chef', 'Chef / Cook');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'waiter-server', 'Waiter / Server');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'bartender', 'Bartender');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'barista', 'Barista');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'hotel-manager', 'Hotel Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'housekeeper', 'Housekeeper');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'concierge', 'Concierge');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'travel-agent', 'Travel Agent');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'tour-guide', 'Tour Guide');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'flight-attendant', 'Flight Attendant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'sommelier', 'Sommelier');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'hospitality-food'), 'baker', 'Baker');

-- --------------------------------------------------------
-- 9. TRANSPORTATION & LOGISTICS
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'truck-driver', 'Truck Driver');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'delivery-driver', 'Delivery Driver');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'warehouse-associate', 'Warehouse Associate');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'pilot', 'Pilot');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'air-traffic-controller', 'Air Traffic Controller');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'logistics-coordinator', 'Logistics Coordinator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'dispatcher', 'Dispatcher');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'bus-driver', 'Bus Driver');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'ship-captain', 'Ship Captain');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'transportation-logistics'), 'forklift-operator', 'Forklift Operator');

-- --------------------------------------------------------
-- 10. ARTS, DESIGN & MEDIA
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'graphic-designer', 'Graphic Designer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'video-editor', 'Video Editor');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'copywriter', 'Copywriter');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'animator', 'Animator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'photographer', 'Photographer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'architect', 'Architect');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'interior-designer', 'Interior Designer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'journalist', 'Journalist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'art-director', 'Art Director');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'creative-media'), 'makeup-artist', 'Makeup Artist');

-- --------------------------------------------------------
-- 11. MANUFACTURING & ENGINEERING
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'mechanical-engineer', 'Mechanical Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'electrical-engineer', 'Electrical Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'civil-engineer', 'Civil Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'chemical-engineer', 'Chemical Engineer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'machine-operator', 'Machine Operator');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'quality-control-inspector', 'Quality Control Inspector');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'industrial-designer', 'Industrial Designer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'plant-manager', 'Plant Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'manufacturing-engineering'), 'welding-technician', 'Welding Technician');

-- --------------------------------------------------------
-- 12. ADMINISTRATION & HR
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'administrative-assistant', 'Administrative Assistant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'hr', 'Human Resources');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'hr-manager', 'HR Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'office-manager', 'Office Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'recruiter', 'Recruiter');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'project-manager', 'Project Manager');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'data-entry-clerk', 'Data Entry Clerk');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'executive-assistant', 'Executive Assistant');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'admin-hr'), 'payroll-specialist', 'Payroll Specialist');

-- --------------------------------------------------------
-- 13. PUBLIC SERVICE & SAFETY
-- --------------------------------------------------------
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'police-officer', 'Police Officer');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'firefighter', 'Firefighter');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'emt-paramedic', 'EMT / Paramedic');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'social-worker', 'Social Worker');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'security-guard', 'Security Guard');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'postal-worker', 'Postal Service Worker');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'park-ranger', 'Park Ranger');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'forensic-scientist', 'Forensic Scientist');
INSERT INTO jobs (sector_id, slug, title) VALUES ((SELECT id FROM sectors WHERE slug = 'public-service'), 'urban-planner', 'Urban Planner');
